package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/database"
)

var ErrReportExists = errors.New("you have already reported this content")
var ErrReportClosed = errors.New("report is already resolved")

type ModerationRepository interface {
	Target(ctx context.Context, targetType, id string) (models.ModerationTarget, error)
	SetRemoved(ctx context.Context, targetType, id string, removed bool) error
	SetLocked(ctx context.Context, postID string, locked bool) error
	CreateReport(ctx context.Context, report models.Report, reporterID string) error
	Reports(ctx context.Context, communityID, status string, limit int) ([]models.Report, error)
	Report(ctx context.Context, communityID, reportID string) (models.Report, error)
	ResolveReport(ctx context.Context, reportID, moderatorID, status, resolution string) error
	Log(ctx context.Context, id, communityID, moderatorID, action, targetType, targetID, note string) error
	ModLog(ctx context.Context, communityID string, limit int) ([]models.ModAction, error)
}

type moderationRepository struct {
	db database.Store
}

func NewModeration(db database.Store) ModerationRepository {
	return &moderationRepository{db: db}
}

func (r *moderationRepository) Target(ctx context.Context, targetType, id string) (models.ModerationTarget, error) {
	target := models.ModerationTarget{Type: targetType, ID: id}
	var query string
	switch targetType {
	case "post":
		query = `SELECT p.id, p.community_id, c.slug, p.author_id, p.title
FROM posts p JOIN communities c ON c.id = p.community_id WHERE p.id = ?`
	case "comment":
		query = `SELECT m.post_id, p.community_id, c.slug, m.author_id, m.body
FROM comments m JOIN posts p ON p.id = m.post_id JOIN communities c ON c.id = p.community_id WHERE m.id = ?`
	default:
		return target, errors.New("target type must be post or comment")
	}
	err := r.db.QueryRowContext(ctx, r.db.Rebind(query), id).Scan(&target.PostID, &target.CommunityID, &target.Slug, &target.AuthorID, &target.Excerpt)
	if errors.Is(err, sql.ErrNoRows) {
		return target, ErrNotFound
	}
	target.Excerpt = excerpt(target.Excerpt)
	return target, err
}

func (r *moderationRepository) SetRemoved(ctx context.Context, targetType, id string, removed bool) error {
	table := "comments"
	if targetType == "post" {
		table = "posts"
	}
	result, err := r.db.ExecContext(ctx, r.db.Rebind("UPDATE "+table+" SET is_removed = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?"), removed, id)
	return requireAffected(result, err)
}

func (r *moderationRepository) SetLocked(ctx context.Context, postID string, locked bool) error {
	result, err := r.db.ExecContext(ctx, r.db.Rebind("UPDATE posts SET is_locked = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?"), locked, postID)
	return requireAffected(result, err)
}

func (r *moderationRepository) CreateReport(ctx context.Context, report models.Report, reporterID string) error {
	result, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO reports (id, community_id, reporter_id, target_type, target_id, reason, details, status, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, 'open', ?)
ON CONFLICT (reporter_id, target_type, target_id) DO NOTHING
`), report.ID, report.CommunityID, reporterID, report.TargetType, report.TargetID, report.Reason, report.Details, report.CreatedAt)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrReportExists
	}
	return nil
}

const reportSelect = `
SELECT r.id, r.community_id, u.username, r.target_type, r.target_id,
       CASE WHEN r.target_type = 'post' THEN r.target_id ELSE COALESCE(cm.post_id, '') END,
       CASE WHEN r.target_type = 'post' THEN COALESCE(p.title, '') ELSE COALESCE(cm.body, '') END,
       r.reason, r.details, r.status, r.resolution, r.created_at, r.resolved_at
FROM reports r
JOIN users u ON u.id = r.reporter_id
LEFT JOIN posts p ON r.target_type = 'post' AND p.id = r.target_id
LEFT JOIN comments cm ON r.target_type = 'comment' AND cm.id = r.target_id
`

func scanReport(scanner interface{ Scan(...any) error }) (models.Report, error) {
	var report models.Report
	err := scanner.Scan(&report.ID, &report.CommunityID, &report.ReporterUsername, &report.TargetType, &report.TargetID,
		&report.PostID, &report.TargetExcerpt, &report.Reason, &report.Details, &report.Status, &report.Resolution,
		&report.CreatedAt, &report.ResolvedAt)
	report.TargetExcerpt = excerpt(report.TargetExcerpt)
	return report, err
}

func (r *moderationRepository) Reports(ctx context.Context, communityID, status string, limit int) ([]models.Report, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(reportSelect+" WHERE r.community_id = ? AND r.status = ? ORDER BY r.created_at ASC LIMIT ?"), communityID, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	reports := make([]models.Report, 0)
	for rows.Next() {
		report, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, rows.Err()
}

func (r *moderationRepository) Report(ctx context.Context, communityID, reportID string) (models.Report, error) {
	report, err := scanReport(r.db.QueryRowContext(ctx, r.db.Rebind(reportSelect+" WHERE r.id = ? AND r.community_id = ?"), reportID, communityID))
	if errors.Is(err, sql.ErrNoRows) {
		return models.Report{}, ErrNotFound
	}
	return report, err
}

// ResolveReport only transitions open reports so concurrent moderators cannot double-resolve.
func (r *moderationRepository) ResolveReport(ctx context.Context, reportID, moderatorID, status, resolution string) error {
	result, err := r.db.ExecContext(ctx, r.db.Rebind(`
UPDATE reports SET status = ?, resolution = ?, resolved_by = ?, resolved_at = ? WHERE id = ? AND status = 'open'
`), status, resolution, moderatorID, time.Now().UTC(), reportID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrReportClosed
	}
	return nil
}

func (r *moderationRepository) Log(ctx context.Context, id, communityID, moderatorID, action, targetType, targetID, note string) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO mod_log (id, community_id, moderator_id, action, target_type, target_id, note, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
`), id, communityID, moderatorID, action, targetType, targetID, note, time.Now().UTC())
	return err
}

func (r *moderationRepository) ModLog(ctx context.Context, communityID string, limit int) ([]models.ModAction, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(`
SELECT l.id, u.username, l.action, l.target_type, l.target_id, l.note, l.created_at
FROM mod_log l JOIN users u ON u.id = l.moderator_id
WHERE l.community_id = ? ORDER BY l.created_at DESC, l.id DESC LIMIT ?
`), communityID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	actions := make([]models.ModAction, 0)
	for rows.Next() {
		var action models.ModAction
		if err := rows.Scan(&action.ID, &action.ModeratorUsername, &action.Action, &action.TargetType, &action.TargetID, &action.Note, &action.CreatedAt); err != nil {
			return nil, err
		}
		actions = append(actions, action)
	}
	return actions, rows.Err()
}

func requireAffected(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func excerpt(value string) string {
	runes := []rune(value)
	if len(runes) > 200 {
		return string(runes[:200])
	}
	return value
}
