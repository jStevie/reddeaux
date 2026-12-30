package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
)

var (
	ErrChatDisabled = errors.New("direct messages are disabled")
	ErrDMNotAllowed = errors.New("this user cannot be messaged under the current direct message policy")
)

type InboxService struct {
	inbox    repository.InboxRepository
	users    repository.UserRepository
	settings *SettingsService
}

func NewInbox(inbox repository.InboxRepository, users repository.UserRepository, settings *SettingsService) *InboxService {
	return &InboxService{inbox: inbox, users: users, settings: settings}
}

func (s *InboxService) Notify(ctx context.Context, userID, kind, title, body, link string) error {
	id, err := NewID()
	if err != nil {
		return err
	}
	return s.inbox.Notify(ctx, models.Notification{
		ID: id, Kind: kind, Title: truncateRunes(title, 200), Body: truncateRunes(body, 300), Link: link, CreatedAt: time.Now().UTC(),
	}, userID)
}

func (s *InboxService) Notifications(ctx context.Context, user models.User, unreadOnly bool) ([]models.Notification, error) {
	return s.inbox.Notifications(ctx, user.ID, unreadOnly, 100)
}

func (s *InboxService) MarkRead(ctx context.Context, user models.User, id string) error {
	return s.inbox.MarkRead(ctx, user.ID, id)
}

func (s *InboxService) MarkAllRead(ctx context.Context, user models.User) error {
	return s.inbox.MarkAllRead(ctx, user.ID)
}

func (s *InboxService) UnreadCounts(ctx context.Context, user models.User) (notifications, messages int, err error) {
	if notifications, err = s.inbox.UnreadCount(ctx, user.ID); err != nil {
		return 0, 0, err
	}
	messages, err = s.inbox.UnreadMessages(ctx, user.ID)
	return notifications, messages, err
}

func (s *InboxService) Send(ctx context.Context, sender models.User, request models.SendMessageRequest) (models.DirectMessage, error) {
	if err := s.requireChat(ctx); err != nil {
		return models.DirectMessage{}, err
	}
	body := strings.TrimSpace(request.Body)
	maxLength, err := s.maxLength(ctx)
	if err != nil {
		return models.DirectMessage{}, err
	}
	if body == "" || len([]rune(body)) > maxLength {
		return models.DirectMessage{}, fmt.Errorf("message must contain between 1 and %d characters", maxLength)
	}
	recipient, err := s.users.FindByUsername(ctx, strings.TrimPrefix(strings.TrimSpace(request.Recipient), "@"))
	if err != nil {
		return models.DirectMessage{}, err
	}
	if recipient.ID == sender.ID {
		return models.DirectMessage{}, errors.New("you cannot message yourself")
	}
	policy, err := s.settings.String(ctx, "chat.dm_policy")
	if err != nil {
		return models.DirectMessage{}, err
	}
	if policy == "shared_community" && !hasRole(sender, "platform_admin") {
		shared, err := s.inbox.SharesCommunity(ctx, sender.ID, recipient.ID)
		if err != nil {
			return models.DirectMessage{}, err
		}
		if !shared {
			return models.DirectMessage{}, ErrDMNotAllowed
		}
	}
	id, err := NewID()
	if err != nil {
		return models.DirectMessage{}, err
	}
	message := models.DirectMessage{ID: id, SenderID: sender.ID, Sender: sender.Username, Body: body, CreatedAt: time.Now().UTC()}
	if err := s.inbox.SendMessage(ctx, message, conversationKey(sender.ID, recipient.ID), sender.ID, recipient.ID); err != nil {
		return models.DirectMessage{}, err
	}
	return message, nil
}

func (s *InboxService) Conversations(ctx context.Context, user models.User) ([]models.Conversation, error) {
	if err := s.requireChat(ctx); err != nil {
		return nil, err
	}
	return s.inbox.Conversations(ctx, user.ID, 100)
}

func (s *InboxService) Thread(ctx context.Context, user models.User, peerUsername string) ([]models.DirectMessage, error) {
	if err := s.requireChat(ctx); err != nil {
		return nil, err
	}
	peer, err := s.users.FindByUsername(ctx, strings.TrimPrefix(peerUsername, "@"))
	if err != nil {
		return nil, err
	}
	key := conversationKey(user.ID, peer.ID)
	if err := s.inbox.MarkThreadRead(ctx, key, user.ID); err != nil {
		return nil, err
	}
	return s.inbox.Thread(ctx, key, 200)
}

func (s *InboxService) requireChat(ctx context.Context) error {
	enabled, err := s.settings.Bool(ctx, "feature.chat")
	if err != nil {
		return err
	}
	if !enabled {
		return ErrChatDisabled
	}
	return nil
}

func (s *InboxService) maxLength(ctx context.Context) (int, error) {
	value, err := s.settings.String(ctx, "chat.max_message_length")
	if err != nil {
		return 0, err
	}
	length, err := strconv.Atoi(value)
	if err != nil || length < 1 {
		return 2000, nil
	}
	return length, nil
}

func conversationKey(a, b string) string {
	pair := []string{a, b}
	sort.Strings(pair)
	return pair[0] + ":" + pair[1]
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}
