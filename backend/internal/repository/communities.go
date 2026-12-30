package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/database"
)

var ErrCommunityExists = errors.New("community already exists")
var ErrFlairExists = errors.New("flair already exists")

type CommunityRepository interface {
	Create(context.Context, models.Community, string, []models.CommunityRule) error
	BySlug(context.Context, string, string) (models.Community, error)
	List(context.Context, string, int) ([]models.Community, error)
	Join(context.Context, string, string) error
	Leave(context.Context, string, string) error
	MemberRole(context.Context, string, string) (string, error)
	ReplaceRules(context.Context, string, []models.CommunityRule) error
	Rules(context.Context, string) ([]models.CommunityRule, error)
	Flairs(context.Context, string) ([]models.Flair, error)
	CreateFlair(context.Context, models.Flair) error
	AssignUserFlair(context.Context, string, string, string) error
}

type communityRepository struct {
	db database.Store
}

func NewCommunities(db database.Store) CommunityRepository {
	return &communityRepository{db: db}
}

func (r *communityRepository) Create(ctx context.Context, community models.Community, ownerID string, rules []models.CommunityRule) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, r.db.Rebind(`
INSERT INTO communities (id, slug, name, description, visibility, created_by)
VALUES (?, ?, ?, ?, ?, ?)
`), community.ID, community.Slug, community.Name, community.Description, community.Visibility, ownerID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrCommunityExists
		}
		return err
	}
	_, err = tx.ExecContext(ctx, r.db.Rebind(`
INSERT INTO community_members (community_id, user_id, role) VALUES (?, ?, 'moderator')
`), community.ID, ownerID)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		_, err = tx.ExecContext(ctx, r.db.Rebind(`
INSERT INTO community_rules (id, community_id, position, title, description) VALUES (?, ?, ?, ?, ?)
`), rule.ID, community.ID, rule.Position, rule.Title, rule.Description)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *communityRepository) BySlug(ctx context.Context, slug, viewerID string) (models.Community, error) {
	query := `
SELECT c.id, c.slug, c.name, c.description, c.visibility,
       (SELECT COUNT(*) FROM community_members m WHERE m.community_id = c.id),
       COALESCE(cm.role, ''),
       c.created_at, c.updated_at
FROM communities c
LEFT JOIN community_members cm ON cm.community_id = c.id AND cm.user_id = ?
WHERE c.slug = ?`
	var community models.Community
	err := r.db.QueryRowContext(ctx, r.db.Rebind(query), viewerID, strings.ToLower(slug)).Scan(
		&community.ID, &community.Slug, &community.Name, &community.Description, &community.Visibility,
		&community.MemberCount, &community.Role, &community.CreatedAt, &community.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Community{}, ErrNotFound
	}
	community.Joined = community.Role != ""
	return community, err
}

func (r *communityRepository) List(ctx context.Context, viewerID string, limit int) ([]models.Community, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(`
SELECT c.id, c.slug, c.name, c.description, c.visibility,
       (SELECT COUNT(*) FROM community_members m WHERE m.community_id = c.id),
       COALESCE(cm.role, ''),
       c.created_at, c.updated_at
FROM communities c
LEFT JOIN community_members cm ON cm.community_id = c.id AND cm.user_id = ?
WHERE c.visibility = 'public'
ORDER BY c.created_at DESC
LIMIT ?`), viewerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	communities := make([]models.Community, 0)
	for rows.Next() {
		var community models.Community
		if err := rows.Scan(
			&community.ID, &community.Slug, &community.Name, &community.Description, &community.Visibility,
			&community.MemberCount, &community.Role, &community.CreatedAt, &community.UpdatedAt,
		); err != nil {
			return nil, err
		}
		community.Joined = community.Role != ""
		communities = append(communities, community)
	}
	return communities, rows.Err()
}

func (r *communityRepository) Join(ctx context.Context, communityID, userID string) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO community_members (community_id, user_id, role) VALUES (?, ?, 'member')
ON CONFLICT (community_id, user_id) DO NOTHING
`), communityID, userID)
	return err
}

func (r *communityRepository) Leave(ctx context.Context, communityID, userID string) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind("DELETE FROM community_members WHERE community_id = ? AND user_id = ? AND role != 'moderator'"), communityID, userID)
	return err
}

func (r *communityRepository) MemberRole(ctx context.Context, communityID, userID string) (string, error) {
	var role string
	err := r.db.QueryRowContext(ctx, r.db.Rebind("SELECT role FROM community_members WHERE community_id = ? AND user_id = ?"), communityID, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return role, err
}

func (r *communityRepository) ReplaceRules(ctx context.Context, communityID string, rules []models.CommunityRule) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, r.db.Rebind("DELETE FROM community_rules WHERE community_id = ?"), communityID); err != nil {
		return err
	}
	for _, rule := range rules {
		if _, err := tx.ExecContext(ctx, r.db.Rebind(`
INSERT INTO community_rules (id, community_id, position, title, description) VALUES (?, ?, ?, ?, ?)
`), rule.ID, communityID, rule.Position, rule.Title, rule.Description); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *communityRepository) Rules(ctx context.Context, communityID string) ([]models.CommunityRule, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind("SELECT id, community_id, position, title, description FROM community_rules WHERE community_id = ? ORDER BY position"), communityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rules := make([]models.CommunityRule, 0)
	for rows.Next() {
		var rule models.CommunityRule
		if err := rows.Scan(&rule.ID, &rule.CommunityID, &rule.Position, &rule.Title, &rule.Description); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func (r *communityRepository) Flairs(ctx context.Context, communityID string) ([]models.Flair, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind("SELECT id, community_id, kind, label, color, position FROM community_flairs WHERE community_id = ? ORDER BY kind, position, label"), communityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	flairs := make([]models.Flair, 0)
	for rows.Next() {
		var flair models.Flair
		if err := rows.Scan(&flair.ID, &flair.CommunityID, &flair.Kind, &flair.Label, &flair.Color, &flair.Position); err != nil {
			return nil, err
		}
		flairs = append(flairs, flair)
	}
	return flairs, rows.Err()
}

func (r *communityRepository) CreateFlair(ctx context.Context, flair models.Flair) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO community_flairs (id, community_id, kind, label, color, position) VALUES (?, ?, ?, ?, ?, ?)
`), flair.ID, flair.CommunityID, flair.Kind, flair.Label, flair.Color, flair.Position)
	if err != nil && isUniqueViolation(err) {
		return ErrFlairExists
	}
	return err
}

func (r *communityRepository) AssignUserFlair(ctx context.Context, communityID, userID, flairID string) error {
	var valid int
	err := r.db.QueryRowContext(ctx, r.db.Rebind(`
SELECT COUNT(*) FROM community_flairs f
JOIN community_members m ON m.community_id = f.community_id
WHERE f.id = ? AND f.community_id = ? AND f.kind = 'user' AND m.user_id = ?
`), flairID, communityID, userID).Scan(&valid)
	if err != nil {
		return err
	}
	if valid == 0 {
		return ErrNotFound
	}
	_, err = r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO user_community_flairs (community_id, user_id, flair_id) VALUES (?, ?, ?)
ON CONFLICT (community_id, user_id) DO UPDATE SET flair_id = EXCLUDED.flair_id
`), communityID, userID, flairID)
	return err
}

func ValidateCommunitySlug(slug string) error {
	if len(slug) < 3 || len(slug) > 24 {
		return fmt.Errorf("community slug must be between 3 and 24 characters")
	}
	for _, char := range slug {
		if !(char >= 'a' && char <= 'z') && !(char >= '0' && char <= '9') && char != '_' {
			return errors.New("community slug may contain lowercase letters, numbers, and underscores")
		}
	}
	return nil
}
