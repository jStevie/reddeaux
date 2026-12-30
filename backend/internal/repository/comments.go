package repository

import (
	"context"
	"database/sql"
	"errors"
	"sort"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/database"
)

type CommentRepository interface {
	Create(context.Context, models.Comment) error
	Tree(context.Context, string, string) ([]models.Comment, error)
	Vote(context.Context, string, string, int) (models.Comment, error)
	ByID(context.Context, string, string) (models.Comment, error)
}

type commentRepository struct {
	db database.Store
}

func NewComments(db database.Store) CommentRepository {
	return &commentRepository{db: db}
}

func (r *commentRepository) Create(ctx context.Context, comment models.Comment) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if comment.ParentID != "" {
		var parentPost string
		err := tx.QueryRowContext(ctx, r.db.Rebind("SELECT post_id FROM comments WHERE id = ?"), comment.ParentID).Scan(&parentPost)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if parentPost != comment.PostID {
			return errors.New("parent comment belongs to another post")
		}
	}
	_, err = tx.ExecContext(ctx, r.db.Rebind(`
INSERT INTO comments (id, post_id, author_id, parent_id, body, created_at, updated_at)
VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?)
`), comment.ID, comment.PostID, comment.AuthorID, comment.ParentID, comment.Body, comment.CreatedAt, comment.UpdatedAt)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, r.db.Rebind(`
UPDATE posts SET comment_count = comment_count + 1, updated_at = CURRENT_TIMESTAMP WHERE id = ?
`), comment.PostID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *commentRepository) Tree(ctx context.Context, postID, viewerID string) ([]models.Comment, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(`
WITH RECURSIVE comment_tree AS (
    SELECT c.*, 0 AS depth
    FROM comments c
    WHERE c.post_id = ? AND c.parent_id IS NULL
    UNION ALL
    SELECT child.*, parent.depth + 1
    FROM comments child
    JOIN comment_tree parent ON child.parent_id = parent.id
    WHERE child.post_id = ?
)
SELECT ct.id, ct.post_id, ct.author_id, u.username, u.display_name,
       COALESCE(ct.parent_id, ''), ct.body, ct.score, ct.upvotes, ct.downvotes,
       COALESCE(v.vote, 0), ct.depth, ct.is_removed, ct.created_at, ct.updated_at
FROM comment_tree ct
JOIN users u ON u.id = ct.author_id
LEFT JOIN comment_votes v ON v.comment_id = ct.id AND v.user_id = ?
ORDER BY ct.created_at ASC
LIMIT 5000
`), postID, postID, viewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	comments := make([]models.Comment, 0)
	for rows.Next() {
		var comment models.Comment
		if err := rows.Scan(
			&comment.ID, &comment.PostID, &comment.AuthorID, &comment.AuthorUsername, &comment.AuthorDisplayName,
			&comment.ParentID, &comment.Body, &comment.Score, &comment.Upvotes, &comment.Downvotes,
			&comment.ViewerVote, &comment.Depth, &comment.IsRemoved, &comment.CreatedAt, &comment.UpdatedAt,
		); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	nodes := make(map[string]*models.Comment, len(comments))
	children := make(map[string][]*models.Comment)
	for index := range comments {
		comments[index].Children = make([]models.Comment, 0)
		nodes[comments[index].ID] = &comments[index]
	}
	roots := make([]models.Comment, 0)
	for index := range comments {
		if comments[index].ParentID == "" {
			roots = append(roots, comments[index])
		} else {
			children[comments[index].ParentID] = append(children[comments[index].ParentID], nodes[comments[index].ID])
		}
	}
	var populate func(*models.Comment)
	populate = func(node *models.Comment) {
		for _, child := range children[node.ID] {
			populate(child)
			node.Children = append(node.Children, *child)
		}
		sort.SliceStable(node.Children, func(i, j int) bool {
			return node.Children[i].CreatedAt.Before(node.Children[j].CreatedAt)
		})
	}
	for index := range roots {
		populate(&roots[index])
	}
	return roots, nil
}

func (r *commentRepository) Vote(ctx context.Context, commentID, userID string, direction int) (models.Comment, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return models.Comment{}, err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, r.db.Rebind("UPDATE comments SET updated_at = updated_at WHERE id = ?"), commentID)
	if err != nil {
		return models.Comment{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return models.Comment{}, err
	}
	if affected == 0 {
		return models.Comment{}, ErrNotFound
	}
	var previous int
	err = tx.QueryRowContext(ctx, r.db.Rebind("SELECT vote FROM comment_votes WHERE comment_id = ? AND user_id = ?"), commentID, userID).Scan(&previous)
	if errors.Is(err, sql.ErrNoRows) {
		previous = 0
	} else if err != nil {
		return models.Comment{}, err
	}
	if previous == direction {
		direction = 0
	}
	switch direction {
	case 0:
		_, err = tx.ExecContext(ctx, r.db.Rebind("DELETE FROM comment_votes WHERE comment_id = ? AND user_id = ?"), commentID, userID)
	case -1, 1:
		_, err = tx.ExecContext(ctx, r.db.Rebind(`
INSERT INTO comment_votes (comment_id, user_id, vote, updated_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)
ON CONFLICT(comment_id, user_id) DO UPDATE SET vote = EXCLUDED.vote, updated_at = CURRENT_TIMESTAMP
`), commentID, userID, direction)
	default:
		return models.Comment{}, errors.New("vote direction must be -1, 0, or 1")
	}
	if err != nil {
		return models.Comment{}, err
	}
	previousUp, previousDown := voteCounters(previous)
	nextUp, nextDown := voteCounters(direction)
	_, err = tx.ExecContext(ctx, r.db.Rebind(`
UPDATE comments SET score = score + ?, upvotes = upvotes + ?, downvotes = downvotes + ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?
`), direction-previous, nextUp-previousUp, nextDown-previousDown, commentID)
	if err != nil {
		return models.Comment{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.Comment{}, err
	}
	return r.ByID(ctx, commentID, userID)
}

func (r *commentRepository) ByID(ctx context.Context, commentID, viewerID string) (models.Comment, error) {
	var comment models.Comment
	err := r.db.QueryRowContext(ctx, r.db.Rebind(`
SELECT c.id, c.post_id, c.author_id, u.username, u.display_name, COALESCE(c.parent_id, ''),
       c.body, c.score, c.upvotes, c.downvotes, COALESCE(v.vote, 0), c.is_removed, c.created_at, c.updated_at
FROM comments c
JOIN users u ON u.id = c.author_id
LEFT JOIN comment_votes v ON v.comment_id = c.id AND v.user_id = ?
WHERE c.id = ?
`), viewerID, commentID).Scan(
		&comment.ID, &comment.PostID, &comment.AuthorID, &comment.AuthorUsername, &comment.AuthorDisplayName,
		&comment.ParentID, &comment.Body, &comment.Score, &comment.Upvotes, &comment.Downvotes,
		&comment.ViewerVote, &comment.IsRemoved, &comment.CreatedAt, &comment.UpdatedAt,
	)
	comment.Children = make([]models.Comment, 0)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Comment{}, ErrNotFound
	}
	return comment, err
}
