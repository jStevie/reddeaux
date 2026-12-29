package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/linkpreview"
	"github.com/reddeaux/reddeaux/internal/repository"
)

func TestPostVoteTallyIsRaceSafe(t *testing.T) {
	communities, users, settings, storage, db, cleanup := testCommunityServices(t)
	defer cleanup()
	ctx := context.Background()
	owner, err := users.Create(ctx, repository.StoredUser{User: models.User{
		ID: "post-owner", Email: "owner@example.com", Username: "post_owner", DisplayName: "Owner",
	}})
	if err != nil {
		t.Fatal(err)
	}
	voterOne, err := users.Create(ctx, repository.StoredUser{User: models.User{
		ID: "voter-one", Email: "one@example.com", Username: "voter_one", DisplayName: "One",
	}})
	if err != nil {
		t.Fatal(err)
	}
	voterTwo, err := users.Create(ctx, repository.StoredUser{User: models.User{
		ID: "voter-two", Email: "two@example.com", Username: "voter_two", DisplayName: "Two",
	}})
	if err != nil {
		t.Fatal(err)
	}
	community, err := communities.Create(ctx, owner, models.CreateCommunityRequest{
		Slug: "posts_test", Name: "Posts Test",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, voter := range []models.User{voterOne, voterTwo} {
		if _, err := communities.Join(ctx, community.Slug, voter); err != nil {
			t.Fatal(err)
		}
	}

	service := NewPosts(repository.NewPosts(db), communities, settings, linkpreview.New(), storage)
	post, err := service.Create(ctx, owner, models.CreatePostRequest{
		CommunitySlug: community.Slug, PostType: "text", Title: "Race-safe voting", Body: "Body",
	})
	if err != nil {
		t.Fatal(err)
	}
	voters := []models.User{voterOne, voterTwo}
	var wait sync.WaitGroup
	results := make(chan error, len(voters))
	for _, voter := range voters {
		wait.Add(1)
		go func(user models.User) {
			defer wait.Done()
			_, voteErr := service.Vote(ctx, post.ID, 1, user)
			results <- voteErr
		}(voter)
	}
	wait.Wait()
	close(results)
	for voteErr := range results {
		if voteErr != nil {
			t.Fatal(voteErr)
		}
	}
	updated, err := service.Get(ctx, post.ID, owner)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Score != 2 || updated.Upvotes != 2 || updated.Downvotes != 0 {
		t.Fatalf("vote totals = score %d, up %d, down %d", updated.Score, updated.Upvotes, updated.Downvotes)
	}

	privateCommunity, err := communities.Create(ctx, owner, models.CreateCommunityRequest{
		Slug: "private_posts", Name: "Private Posts", Visibility: "private",
	})
	if err != nil {
		t.Fatal(err)
	}
	privatePost, err := service.Create(ctx, owner, models.CreatePostRequest{
		CommunitySlug: privateCommunity.Slug, PostType: "text", Title: "Private post", Body: "Secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	publicFeed, err := service.List(ctx, models.PostListFilter{Sort: "new", TimeRange: "all"}, models.User{})
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range publicFeed {
		if candidate.ID == privatePost.ID {
			t.Fatal("private post leaked into anonymous feed")
		}
	}
	if _, err := service.Get(ctx, privatePost.ID, models.User{}); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("anonymous private post lookup error = %v", err)
	}
	if _, err := service.Vote(ctx, privatePost.ID, 1, models.User{ID: "outsider"}); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("outsider private post vote error = %v", err)
	}
}
