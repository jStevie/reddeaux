package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/database"
	"github.com/reddeaux/reddeaux/internal/ranking"
)

type PostRepository interface {
	Create(context.Context, models.Post) error
	Get(context.Context, string, string) (models.Post, error)
	List(context.Context, models.PostListFilter) ([]models.Post, error)
	Vote(context.Context, string, string, int) (models.Post, error)
	RecalculateHot(context.Context, int) (int, error)
}

type postRepository struct {
	db database.Store
}

func NewPosts(db database.Store) PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(ctx context.Context, post models.Post) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, r.db.Rebind(`
INSERT INTO posts (
	id, community_id, author_id, post_type, title, body, link_url,
	og_title, og_description, og_image_url, flair_id, created_at, updated_at, hot_score
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?)
`), post.ID, post.CommunityID, post.AuthorID, post.PostType, post.Title, post.Body, post.LinkURL,
		post.OGTitle, post.OGDescription, post.OGImageURL, post.FlairID, post.CreatedAt, post.UpdatedAt, ranking.Hot(0, post.CreatedAt))
	if err != nil {
		return err
	}
	for _, media := range post.Media {
		_, err := tx.ExecContext(ctx, r.db.Rebind(`
INSERT INTO post_media (id, post_id, storage_key, url, content_type, position) VALUES (?, ?, ?, ?, ?, ?)
`), media.ID, post.ID, media.StorageKey, media.URL, media.ContentType, media.Position)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *postRepository) Get(ctx context.Context, postID, viewerID string) (models.Post, error) {
	post, err := r.scanPost(ctx, postID, viewerID)
	if err != nil {
		return models.Post{}, err
	}
	media, err := r.mediaFor(ctx, []models.Post{post})
	if err != nil {
		return models.Post{}, err
	}
	if items, ok := media[post.ID]; ok {
		post.Media = items
	}
	return post, nil
}

func (r *postRepository) List(ctx context.Context, filter models.PostListFilter) ([]models.Post, error) {
	conditions := []string{
		"p.is_removed = FALSE",
		"(c.visibility = 'public' OR EXISTS (SELECT 1 FROM community_members visibility_member WHERE visibility_member.community_id = c.id AND visibility_member.user_id = ?))",
	}
	args := []any{filter.ViewerID, filter.ViewerID}
	if filter.Community != "" {
		conditions = append(conditions, "c.slug = ?")
		args = append(args, strings.ToLower(filter.Community))
	}
	cutoff := timeCutoff(filter.TimeRange)
	if !cutoff.IsZero() {
		conditions = append(conditions, "p.created_at >= ?")
		args = append(args, cutoff)
	}
	query := postSelect + " WHERE " + strings.Join(conditions, " AND ") + " ORDER BY " + postOrder(filter.Sort) + " LIMIT ?"
	args = append(args, filter.Limit)
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	posts := make([]models.Post, 0)
	for rows.Next() {
		post, err := scanPostRow(rows)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	media, err := r.mediaFor(ctx, posts)
	if err != nil {
		return nil, err
	}
	for index := range posts {
		if items, ok := media[posts[index].ID]; ok {
			posts[index].Media = items
		}
	}
	return posts, nil
}

func (r *postRepository) Vote(ctx context.Context, postID, userID string, direction int) (models.Post, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return models.Post{}, err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, r.db.Rebind("UPDATE posts SET updated_at = updated_at WHERE id = ?"), postID)
	if err != nil {
		return models.Post{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return models.Post{}, err
	}
	if affected == 0 {
		return models.Post{}, ErrNotFound
	}
	var previous int
	err = tx.QueryRowContext(ctx, r.db.Rebind("SELECT vote FROM post_votes WHERE post_id = ? AND user_id = ?"), postID, userID).Scan(&previous)
	if errors.Is(err, sql.ErrNoRows) {
		previous = 0
	} else if err != nil {
		return models.Post{}, err
	}
	if previous == direction {
		direction = 0
	}
	switch direction {
	case 0:
		_, err = tx.ExecContext(ctx, r.db.Rebind("DELETE FROM post_votes WHERE post_id = ? AND user_id = ?"), postID, userID)
	case -1, 1:
		_, err = tx.ExecContext(ctx, r.db.Rebind(`
INSERT INTO post_votes (post_id, user_id, vote, updated_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)
ON CONFLICT(post_id, user_id) DO UPDATE SET vote = EXCLUDED.vote, updated_at = CURRENT_TIMESTAMP
`), postID, userID, direction)
	default:
		return models.Post{}, errors.New("vote direction must be -1, 0, or 1")
	}
	if err != nil {
		return models.Post{}, err
	}
	previousUp, previousDown := voteCounters(previous)
	nextUp, nextDown := voteCounters(direction)
	_, err = tx.ExecContext(ctx, r.db.Rebind(`
UPDATE posts
SET score = score + ?,
    upvotes = upvotes + ?,
    downvotes = downvotes + ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
`), direction-previous, nextUp-previousUp, nextDown-previousDown, postID)
	if err != nil {
		return models.Post{}, err
	}
	var score, upvotes, downvotes int
	var createdAt time.Time
	err = tx.QueryRowContext(ctx, r.db.Rebind("SELECT score, upvotes, downvotes, created_at FROM posts WHERE id = ?"), postID).Scan(&score, &upvotes, &downvotes, &createdAt)
	if err != nil {
		return models.Post{}, err
	}
	_, err = tx.ExecContext(ctx, r.db.Rebind("UPDATE posts SET hot_score = ?, controversial_score = ? WHERE id = ?"),
		ranking.Hot(score, createdAt), ranking.Controversial(upvotes, downvotes), postID)
	if err != nil {
		return models.Post{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.Post{}, err
	}
	return r.Get(ctx, postID, userID)
}

func (r *postRepository) RecalculateHot(ctx context.Context, limit int) (int, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(`
SELECT id, score, created_at
FROM posts
WHERE is_removed = FALSE
ORDER BY created_at DESC
LIMIT ?
`), limit)
	if err != nil {
		return 0, err
	}
	type candidate struct {
		id        string
		score     int
		createdAt time.Time
	}
	candidates := make([]candidate, 0, limit)
	for rows.Next() {
		var item candidate
		if err := rows.Scan(&item.id, &item.score, &item.createdAt); err != nil {
			rows.Close()
			return 0, err
		}
		candidates = append(candidates, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	_ = rows.Close()
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	for _, item := range candidates {
		if _, err := tx.ExecContext(ctx, r.db.Rebind("UPDATE posts SET hot_score = ? WHERE id = ?"), ranking.Hot(item.score, item.createdAt), item.id); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(candidates), nil
}

func (r *postRepository) scanPost(ctx context.Context, postID, viewerID string) (models.Post, error) {
	row := r.db.QueryRowContext(ctx, r.db.Rebind(postSelect+" WHERE p.id = ? AND p.is_removed = FALSE"), viewerID, postID)
	post, err := scanPostRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Post{}, ErrNotFound
	}
	return post, err
}

type scanner interface {
	Scan(...any) error
}

func scanPostRow(row scanner) (models.Post, error) {
	var post models.Post
	post.Media = make([]models.PostMedia, 0)
	err := row.Scan(
		&post.ID, &post.CommunityID, &post.CommunitySlug, &post.CommunityName,
		&post.AuthorID, &post.AuthorUsername, &post.AuthorDisplayName,
		&post.PostType, &post.Title, &post.Body, &post.LinkURL, &post.OGTitle, &post.OGDescription, &post.OGImageURL,
		&post.FlairID, &post.FlairLabel, &post.FlairColor,
		&post.Score, &post.Upvotes, &post.Downvotes, &post.CommentCount, &post.ViewerVote,
		&post.IsPinned, &post.IsLocked, &post.CreatedAt, &post.UpdatedAt,
	)
	return post, err
}

const postSelect = `
SELECT p.id, p.community_id, c.slug, c.name,
       u.id, u.username, u.display_name,
       p.post_type, p.title, p.body, COALESCE(p.link_url, ''),
       COALESCE(p.og_title, ''), COALESCE(p.og_description, ''), COALESCE(p.og_image_url, ''),
       COALESCE(p.flair_id, ''), COALESCE(f.label, ''), COALESCE(f.color, ''),
       p.score, p.upvotes, p.downvotes, p.comment_count, COALESCE(v.vote, 0),
       p.is_pinned, p.is_locked, p.created_at, p.updated_at
FROM posts p
JOIN communities c ON c.id = p.community_id
JOIN users u ON u.id = p.author_id
LEFT JOIN community_flairs f ON f.id = p.flair_id
LEFT JOIN post_votes v ON v.post_id = p.id AND v.user_id = ?`

func (r *postRepository) mediaFor(ctx context.Context, posts []models.Post) (map[string][]models.PostMedia, error) {
	media := make(map[string][]models.PostMedia)
	if len(posts) == 0 {
		return media, nil
	}
	placeholders := make([]string, len(posts))
	args := make([]any, len(posts))
	for index, post := range posts {
		placeholders[index] = "?"
		args[index] = post.ID
	}
	query := "SELECT id, post_id, storage_key, url, content_type, position FROM post_media WHERE post_id IN (" +
		strings.Join(placeholders, ",") + ") ORDER BY position"
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item models.PostMedia
		var postID string
		if err := rows.Scan(&item.ID, &postID, &item.StorageKey, &item.URL, &item.ContentType, &item.Position); err != nil {
			return nil, err
		}
		media[postID] = append(media[postID], item)
	}
	return media, rows.Err()
}

func postOrder(sort string) string {
	switch sort {
	case "new":
		return "p.is_pinned DESC, p.created_at DESC"
	case "top":
		return "p.is_pinned DESC, p.score DESC, p.created_at DESC"
	case "controversial":
		return "p.is_pinned DESC, p.controversial_score DESC, p.comment_count DESC"
	default:
		return "p.is_pinned DESC, p.hot_score DESC, p.created_at DESC"
	}
}

func timeCutoff(value string) time.Time {
	now := time.Now().UTC()
	switch value {
	case "hour":
		return now.Add(-time.Hour)
	case "day":
		return now.Add(-24 * time.Hour)
	case "week":
		return now.Add(-7 * 24 * time.Hour)
	case "month":
		return now.AddDate(0, -1, 0)
	case "year":
		return now.AddDate(-1, 0, 0)
	default:
		return time.Time{}
	}
}

func voteCounters(value int) (int, int) {
	switch value {
	case 1:
		return 1, 0
	case -1:
		return 0, 1
	default:
		return 0, 0
	}
}
