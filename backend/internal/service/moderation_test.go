package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/linkpreview"
	"github.com/reddeaux/reddeaux/internal/repository"
)

func TestModerationReportsRemovalAndInbox(t *testing.T) {
	communities, users, settings, storage, db, cleanup := testCommunityServices(t)
	defer cleanup()
	ctx := context.Background()
	newUser := func(name string) models.User {
		user, err := users.Create(ctx, repository.StoredUser{User: models.User{
			ID: "id-" + name, Email: name + "@example.com", Username: name, DisplayName: name,
		}})
		if err != nil {
			t.Fatal(err)
		}
		return user
	}
	mod, author, reporter, outsider := newUser("mod_user"), newUser("author_user"), newUser("reporter_user"), newUser("outsider_user")
	community, err := communities.Create(ctx, mod, models.CreateCommunityRequest{Slug: "mod_test", Name: "Mod Test"})
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range []models.User{author, reporter} {
		if _, err := communities.Join(ctx, community.Slug, member); err != nil {
			t.Fatal(err)
		}
	}
	posts := NewPosts(repository.NewPosts(db), communities, settings, linkpreview.New(), storage)
	inbox := NewInbox(repository.NewInbox(db), users, settings)
	comments := NewComments(repository.NewComments(db), posts, inbox)
	moderation := NewModeration(repository.NewModeration(db), communities, inbox)

	post, err := posts.Create(ctx, author, models.CreatePostRequest{CommunitySlug: community.Slug, PostType: "text", Title: "Spam post", Body: "buy now"})
	if err != nil {
		t.Fatal(err)
	}
	reply, err := comments.Create(ctx, post.ID, reporter, models.CreateCommentRequest{Body: "nice"})
	if err != nil {
		t.Fatal(err)
	}
	notes, err := inbox.Notifications(ctx, author, true)
	if err != nil || len(notes) != 1 || notes[0].Kind != "reply" {
		t.Fatalf("reply notifications = %+v, err = %v", notes, err)
	}

	request := models.CreateReportRequest{Reason: "spam"}
	if err := moderation.Report(ctx, "post", post.ID, author, request); err == nil {
		t.Fatal("authors must not report their own content")
	}
	if err := moderation.Report(ctx, "post", post.ID, reporter, request); err != nil {
		t.Fatal(err)
	}
	if err := moderation.Report(ctx, "post", post.ID, reporter, request); !errors.Is(err, repository.ErrReportExists) {
		t.Fatalf("duplicate report error = %v", err)
	}
	if _, err := moderation.Reports(ctx, community.Slug, "open", reporter); !errors.Is(err, ErrCommunityPermission) {
		t.Fatalf("non-moderator queue error = %v", err)
	}
	if err := moderation.Act(ctx, "post", post.ID, "remove", "", reporter); !errors.Is(err, ErrCommunityPermission) {
		t.Fatalf("non-moderator removal error = %v", err)
	}
	queue, err := moderation.Reports(ctx, community.Slug, "open", mod)
	if err != nil || len(queue) != 1 || queue[0].TargetExcerpt != "Spam post" {
		t.Fatalf("queue = %+v, err = %v", queue, err)
	}

	resolve := models.ResolveReportRequest{Action: "remove", Note: "spam"}
	if err := moderation.ResolveReport(ctx, community.Slug, queue[0].ID, mod, resolve); err != nil {
		t.Fatal(err)
	}
	if err := moderation.ResolveReport(ctx, community.Slug, queue[0].ID, mod, resolve); !errors.Is(err, repository.ErrReportClosed) {
		t.Fatalf("second resolution error = %v", err)
	}
	if _, err := posts.Get(ctx, post.ID, author); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("removed post lookup error = %v", err)
	}
	if err := moderation.Act(ctx, "post", post.ID, "restore", "", mod); err != nil {
		t.Fatal(err)
	}
	if err := moderation.Act(ctx, "post", post.ID, "lock", "", mod); err != nil {
		t.Fatal(err)
	}
	if _, err := comments.Create(ctx, post.ID, reporter, models.CreateCommentRequest{Body: "late"}); !errors.Is(err, ErrPostLocked) {
		t.Fatalf("locked comment error = %v", err)
	}
	if err := moderation.Act(ctx, "comment", reply.ID, "remove", "", mod); err != nil {
		t.Fatal(err)
	}
	if err := moderation.Act(ctx, "comment", reply.ID, "lock", "", mod); !errors.Is(err, ErrInvalidModeration) {
		t.Fatalf("invalid comment action error = %v", err)
	}
	log, err := moderation.Log(ctx, community.Slug, mod)
	if err != nil || len(log) != 4 {
		t.Fatalf("mod log = %+v, err = %v", log, err)
	}
	removedNotes, err := inbox.Notifications(ctx, author, true)
	if err != nil || len(removedNotes) != 2 || removedNotes[0].Kind != "moderation" {
		t.Fatalf("author notifications = %+v, err = %v", removedNotes, err)
	}
	if err := inbox.MarkAllRead(ctx, author); err != nil {
		t.Fatal(err)
	}
	if count, _, err := inbox.UnreadCounts(ctx, author); err != nil || count != 0 {
		t.Fatalf("unread = %d, err = %v", count, err)
	}

	// Direct messages: threading, read state, length limit, and shared-community policy.
	if _, err := inbox.Send(ctx, author, models.SendMessageRequest{Recipient: author.Username, Body: "hi"}); err == nil {
		t.Fatal("self messages must be rejected")
	}
	if _, err := inbox.Send(ctx, author, models.SendMessageRequest{Recipient: "@" + outsider.Username, Body: strings.Repeat("x", 2001)}); err == nil {
		t.Fatal("overlong messages must be rejected")
	}
	if _, err := inbox.Send(ctx, author, models.SendMessageRequest{Recipient: outsider.Username, Body: "hello"}); err != nil {
		t.Fatal(err)
	}
	if _, err := inbox.Send(ctx, outsider, models.SendMessageRequest{Recipient: author.Username, Body: "hey"}); err != nil {
		t.Fatal(err)
	}
	conversations, err := inbox.Conversations(ctx, author)
	if err != nil || len(conversations) != 1 || conversations[0].Unread != 1 || conversations[0].LastMessage != "hey" {
		t.Fatalf("conversations = %+v, err = %v", conversations, err)
	}
	thread, err := inbox.Thread(ctx, author, outsider.Username)
	if err != nil || len(thread) != 2 || thread[0].Body != "hello" {
		t.Fatalf("thread = %+v, err = %v", thread, err)
	}
	if _, messages, _ := inbox.UnreadCounts(ctx, author); messages != 0 {
		t.Fatalf("unread messages after reading = %d", messages)
	}
	if err := settings.Update(ctx, []SettingUpdate{{Key: "chat.dm_policy", Value: "shared_community"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := inbox.Send(ctx, author, models.SendMessageRequest{Recipient: outsider.Username, Body: "again"}); !errors.Is(err, ErrDMNotAllowed) {
		t.Fatalf("shared community policy error = %v", err)
	}
	if err := settings.Update(ctx, []SettingUpdate{{Key: "feature.chat", Value: "false"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := inbox.Conversations(ctx, author); !errors.Is(err, ErrChatDisabled) {
		t.Fatalf("disabled chat error = %v", err)
	}
}
