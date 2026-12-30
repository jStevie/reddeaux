package repository

import (
	"context"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/database"
)

type InboxRepository interface {
	Notify(ctx context.Context, notification models.Notification, userID string) error
	Notifications(ctx context.Context, userID string, unreadOnly bool, limit int) ([]models.Notification, error)
	MarkRead(ctx context.Context, userID, notificationID string) error
	MarkAllRead(ctx context.Context, userID string) error
	UnreadCount(ctx context.Context, userID string) (int, error)
	SendMessage(ctx context.Context, message models.DirectMessage, key, senderID, recipientID string) error
	Conversations(ctx context.Context, userID string, limit int) ([]models.Conversation, error)
	Thread(ctx context.Context, key string, limit int) ([]models.DirectMessage, error)
	MarkThreadRead(ctx context.Context, key, recipientID string) error
	UnreadMessages(ctx context.Context, userID string) (int, error)
	SharesCommunity(ctx context.Context, userA, userB string) (bool, error)
}

type inboxRepository struct {
	db database.Store
}

func NewInbox(db database.Store) InboxRepository {
	return &inboxRepository{db: db}
}

func (r *inboxRepository) Notify(ctx context.Context, n models.Notification, userID string) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO notifications (id, user_id, kind, title, body, link, is_read, created_at) VALUES (?, ?, ?, ?, ?, ?, FALSE, ?)
`), n.ID, userID, n.Kind, n.Title, n.Body, n.Link, n.CreatedAt)
	return err
}

func (r *inboxRepository) Notifications(ctx context.Context, userID string, unreadOnly bool, limit int) ([]models.Notification, error) {
	query := "SELECT id, kind, title, body, link, is_read, created_at FROM notifications WHERE user_id = ?"
	if unreadOnly {
		query += " AND is_read = FALSE"
	}
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(query+" ORDER BY created_at DESC, id DESC LIMIT ?"), userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]models.Notification, 0)
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.Kind, &n.Title, &n.Body, &n.Link, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	return items, rows.Err()
}

func (r *inboxRepository) MarkRead(ctx context.Context, userID, notificationID string) error {
	result, err := r.db.ExecContext(ctx, r.db.Rebind("UPDATE notifications SET is_read = TRUE WHERE id = ? AND user_id = ?"), notificationID, userID)
	return requireAffected(result, err)
}

func (r *inboxRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind("UPDATE notifications SET is_read = TRUE WHERE user_id = ? AND is_read = FALSE"), userID)
	return err
}

func (r *inboxRepository) UnreadCount(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, r.db.Rebind("SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = FALSE"), userID).Scan(&count)
	return count, err
}

func (r *inboxRepository) SendMessage(ctx context.Context, m models.DirectMessage, key, senderID, recipientID string) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO direct_messages (id, conversation_key, sender_id, recipient_id, body, is_read, created_at) VALUES (?, ?, ?, ?, ?, FALSE, ?)
`), m.ID, key, senderID, recipientID, m.Body, m.CreatedAt)
	return err
}

func (r *inboxRepository) Conversations(ctx context.Context, userID string, limit int) ([]models.Conversation, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(`
SELECT u.id, u.username, u.display_name, m.body, m.created_at,
       (SELECT COUNT(*) FROM direct_messages x WHERE x.conversation_key = m.conversation_key AND x.recipient_id = ? AND x.is_read = FALSE)
FROM direct_messages m
JOIN users u ON u.id = CASE WHEN m.sender_id = ? THEN m.recipient_id ELSE m.sender_id END
WHERE (m.sender_id = ? OR m.recipient_id = ?)
AND m.id = (
    SELECT l.id FROM direct_messages l WHERE l.conversation_key = m.conversation_key
    ORDER BY l.created_at DESC, l.id DESC LIMIT 1
)
ORDER BY m.created_at DESC, m.id DESC LIMIT ?
`), userID, userID, userID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]models.Conversation, 0)
	for rows.Next() {
		var c models.Conversation
		if err := rows.Scan(&c.PeerID, &c.PeerUsername, &c.PeerDisplayName, &c.LastMessage, &c.LastAt, &c.Unread); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *inboxRepository) Thread(ctx context.Context, key string, limit int) ([]models.DirectMessage, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(`
SELECT * FROM (
    SELECT m.id, m.sender_id, u.username, m.body, m.is_read, m.created_at
    FROM direct_messages m JOIN users u ON u.id = m.sender_id
    WHERE m.conversation_key = ? ORDER BY m.created_at DESC, m.id DESC LIMIT ?
) recent ORDER BY created_at ASC, id ASC
`), key, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]models.DirectMessage, 0)
	for rows.Next() {
		var m models.DirectMessage
		if err := rows.Scan(&m.ID, &m.SenderID, &m.Sender, &m.Body, &m.IsRead, &m.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *inboxRepository) MarkThreadRead(ctx context.Context, key, recipientID string) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind("UPDATE direct_messages SET is_read = TRUE WHERE conversation_key = ? AND recipient_id = ? AND is_read = FALSE"), key, recipientID)
	return err
}

func (r *inboxRepository) UnreadMessages(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, r.db.Rebind("SELECT COUNT(*) FROM direct_messages WHERE recipient_id = ? AND is_read = FALSE"), userID).Scan(&count)
	return count, err
}

func (r *inboxRepository) SharesCommunity(ctx context.Context, userA, userB string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, r.db.Rebind(`
SELECT COUNT(*) FROM community_members a JOIN community_members b ON a.community_id = b.community_id
WHERE a.user_id = ? AND b.user_id = ?
`), userA, userB).Scan(&count)
	return count > 0, err
}
