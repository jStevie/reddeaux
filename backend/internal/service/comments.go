package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
)

type CommentService struct {
	comments repository.CommentRepository
	posts    *PostService
	inbox    *InboxService
}

func NewComments(comments repository.CommentRepository, posts *PostService, inbox *InboxService) *CommentService {
	return &CommentService{comments: comments, posts: posts, inbox: inbox}
}

func (s *CommentService) Create(ctx context.Context, postID string, user models.User, request models.CreateCommentRequest) (models.Comment, error) {
	post, err := s.posts.Get(ctx, postID, user)
	if err != nil {
		return models.Comment{}, err
	}
	if post.IsLocked {
		return models.Comment{}, ErrPostLocked
	}
	request.Body = strings.TrimSpace(request.Body)
	if len(request.Body) == 0 || len(request.Body) > 10_000 {
		return models.Comment{}, errors.New("comment body must be between 1 and 10000 characters")
	}
	id, err := NewID()
	if err != nil {
		return models.Comment{}, err
	}
	now := time.Now().UTC()
	comment := models.Comment{
		ID: id, PostID: postID, AuthorID: user.ID, ParentID: request.ParentID,
		Body: request.Body, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.comments.Create(ctx, comment); err != nil {
		return models.Comment{}, err
	}
	created, err := s.comments.ByID(ctx, id, user.ID)
	if err != nil {
		return models.Comment{}, err
	}
	s.notifyReply(ctx, post, created, user)
	return created, nil
}

// notifyReply is best-effort: a failed notification must not fail a stored comment.
func (s *CommentService) notifyReply(ctx context.Context, post models.Post, comment models.Comment, author models.User) {
	recipient, title := post.AuthorID, "@"+author.Username+" commented on your post"
	if comment.ParentID != "" {
		parent, err := s.comments.ByID(ctx, comment.ParentID, author.ID)
		if err != nil {
			return
		}
		recipient, title = parent.AuthorID, "@"+author.Username+" replied to your comment"
	}
	if recipient == author.ID {
		return
	}
	_ = s.inbox.Notify(ctx, recipient, "reply", title, comment.Body, "/posts/"+post.ID)
}

func (s *CommentService) Tree(ctx context.Context, postID string, user models.User) ([]models.Comment, error) {
	if _, err := s.posts.Get(ctx, postID, user); err != nil {
		return nil, err
	}
	comments, err := s.comments.Tree(ctx, postID, user.ID)
	if err != nil {
		return nil, err
	}
	scrubRemoved(comments)
	return comments, nil
}

func (s *CommentService) Vote(ctx context.Context, commentID string, direction int, user models.User) (models.Comment, error) {
	comment, err := s.comments.ByID(ctx, commentID, user.ID)
	if err != nil {
		return models.Comment{}, err
	}
	if _, err := s.posts.Get(ctx, comment.PostID, user); err != nil {
		return models.Comment{}, err
	}
	return s.comments.Vote(ctx, commentID, user.ID, direction)
}

func scrubRemoved(comments []models.Comment) {
	for index := range comments {
		if comments[index].IsRemoved {
			comments[index].Body = "[removed]"
		}
		scrubRemoved(comments[index].Children)
	}
}
