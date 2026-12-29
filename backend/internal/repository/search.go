package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/database"
)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

type SearchRepository interface {
	Search(context.Context, string, string, int) ([]models.SearchResult, error)
}

type searchRepository struct {
	db database.Store
}

func NewSearch(db database.Store) SearchRepository {
	return &searchRepository{db: db}
}

func (r *searchRepository) Search(ctx context.Context, query, viewerID string, limit int) ([]models.SearchResult, error) {
	pattern := "%" + likeEscaper.Replace(strings.ToLower(strings.TrimSpace(query))) + "%"
	results := make([]models.SearchResult, 0, limit*3)

	communityRows, err := r.db.QueryContext(ctx, r.db.Rebind(`
SELECT c.id, c.name, c.slug, c.description
FROM communities c
WHERE (c.visibility = 'public' OR EXISTS (
	SELECT 1 FROM community_members m WHERE m.community_id = c.id AND m.user_id = ?
))
AND (LOWER(c.name) LIKE ? ESCAPE '\' OR LOWER(c.slug) LIKE ? ESCAPE '\' OR LOWER(c.description) LIKE ? ESCAPE '\')
ORDER BY c.name LIMIT ?
`), viewerID, pattern, pattern, pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("search communities: %w", err)
	}
	for communityRows.Next() {
		var result models.SearchResult
		if err := communityRows.Scan(&result.ID, &result.Title, &result.CommunitySlug, &result.Subtitle); err != nil {
			communityRows.Close()
			return nil, err
		}
		result.Type = "community"
		results = append(results, result)
	}
	communityRows.Close()
	if err := communityRows.Err(); err != nil {
		return nil, err
	}

	postRows, err := r.db.QueryContext(ctx, r.db.Rebind(`
SELECT p.id, p.title, c.slug
FROM posts p
JOIN communities c ON c.id = p.community_id
WHERE p.is_removed = FALSE
AND (c.visibility = 'public' OR EXISTS (
	SELECT 1 FROM community_members m WHERE m.community_id = c.id AND m.user_id = ?
))
AND (LOWER(p.title) LIKE ? ESCAPE '\' OR LOWER(p.body) LIKE ? ESCAPE '\')
ORDER BY p.hot_score DESC, p.created_at DESC LIMIT ?
`), viewerID, pattern, pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("search posts: %w", err)
	}
	for postRows.Next() {
		var result models.SearchResult
		if err := postRows.Scan(&result.ID, &result.Title, &result.CommunitySlug); err != nil {
			postRows.Close()
			return nil, err
		}
		result.Type = "post"
		result.URL = "/posts/" + result.ID
		result.Subtitle = "/" + result.CommunitySlug
		results = append(results, result)
	}
	postRows.Close()
	if err := postRows.Err(); err != nil {
		return nil, err
	}

	userRows, err := r.db.QueryContext(ctx, r.db.Rebind(`
SELECT id, username, display_name
FROM users
WHERE LOWER(username) LIKE ? ESCAPE '\' OR LOWER(display_name) LIKE ? ESCAPE '\'
ORDER BY username LIMIT ?
`), pattern, pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}
	for userRows.Next() {
		var result models.SearchResult
		if err := userRows.Scan(&result.ID, &result.Title, &result.Subtitle); err != nil {
			userRows.Close()
			return nil, err
		}
		result.Type = "user"
		results = append(results, result)
	}
	userRows.Close()
	return results, userRows.Err()
}
