package service

import (
	"context"
	"testing"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/linkpreview"
	"github.com/reddeaux/reddeaux/internal/repository"
)

func TestRecursiveCommentsAndVoting(t *testing.T) {
	communities, users, settings, storage, db, cleanup := testCommunityServices(t)
	defer cleanup()
	ctx := context.Background()
	owner, err := users.Create(ctx, repository.StoredUser{User: models.User{
		ID: "comment-owner", Email: "comment@example.com", Username: "comment_owner", DisplayName: "Commenter",
	}})
	if err != nil {
		t.Fatal(err)
	}
	community, err := communities.Create(ctx, owner, models.CreateCommunityRequest{
		Slug: "comments_test", Name: "Comments Test",
	})
	if err != nil {
		t.Fatal(err)
	}
	posts := NewPosts(repository.NewPosts(db), communities, settings, linkpreview.New(), storage)
	post, err := posts.Create(ctx, owner, models.CreatePostRequest{
		CommunitySlug: community.Slug, PostType: "text", Title: "Thread", Body: "Thread body",
	})
	if err != nil {
		t.Fatal(err)
	}
	comments := NewComments(repository.NewComments(db), posts, NewInbox(repository.NewInbox(db), users, settings))
	parent, err := comments.Create(ctx, post.ID, owner, models.CreateCommentRequest{Body: "root"})
	if err != nil {
		t.Fatal(err)
	}
	child := parent
	for depth := 1; depth <= 12; depth++ {
		child, err = comments.Create(ctx, post.ID, owner, models.CreateCommentRequest{
			ParentID: child.ID, Body: "nested",
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	tree, err := comments.Tree(ctx, post.ID, owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(tree) != 1 {
		t.Fatalf("root comments = %d", len(tree))
	}
	node := tree[0]
	for depth := 1; depth <= 12; depth++ {
		if len(node.Children) != 1 {
			t.Fatalf("depth %d children = %d", depth, len(node.Children))
		}
		node = node.Children[0]
	}
	voted, err := comments.Vote(ctx, child.ID, 1, owner)
	if err != nil {
		t.Fatal(err)
	}
	if voted.Score != 1 || voted.ViewerVote != 1 {
		t.Fatalf("voted comment = %+v", voted)
	}
}
