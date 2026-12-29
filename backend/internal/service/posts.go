package service

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/linkpreview"
	"github.com/reddeaux/reddeaux/internal/repository"
)

var ErrPostLocked = errors.New("post is locked")

type PostService struct {
	posts       repository.PostRepository
	communities *CommunityService
	settings    *SettingsService
	preview     *linkpreview.Provider
	storage     *StorageService
}

func NewPosts(posts repository.PostRepository, communities *CommunityService, settings *SettingsService, preview *linkpreview.Provider, storage *StorageService) *PostService {
	return &PostService{posts: posts, communities: communities, settings: settings, preview: preview, storage: storage}
}

func (s *PostService) Create(ctx context.Context, user models.User, request models.CreatePostRequest) (models.Post, error) {
	request.Title = strings.TrimSpace(request.Title)
	request.Body = strings.TrimSpace(request.Body)
	request.PostType = strings.ToLower(strings.TrimSpace(request.PostType))
	if len(request.Title) < 3 || len(request.Title) > 300 {
		return models.Post{}, errors.New("post title must be between 3 and 300 characters")
	}
	if len(request.Body) > 40_000 {
		return models.Post{}, errors.New("post body must be 40000 characters or fewer")
	}
	community, err := s.communities.Get(ctx, request.CommunitySlug, user)
	if err != nil {
		return models.Post{}, err
	}
	if !community.Joined && !hasRole(user, "platform_admin") {
		return models.Post{}, ErrCommunityPermission
	}
	now := time.Now().UTC()
	id, err := NewID()
	if err != nil {
		return models.Post{}, err
	}
	post := models.Post{
		ID: id, CommunityID: community.ID, AuthorID: user.ID, PostType: request.PostType,
		Title: request.Title, Body: request.Body, FlairID: request.FlairID, CreatedAt: now, UpdatedAt: now,
		Upvotes: 0, Downvotes: 0,
	}
	switch request.PostType {
	case "text":
		if request.LinkURL != "" || len(request.Media) > 0 {
			return models.Post{}, errors.New("text posts cannot include a link or media gallery")
		}
	case "link":
		if strings.TrimSpace(request.LinkURL) == "" {
			return models.Post{}, errors.New("link posts require a URL")
		}
		preview, err := s.preview.Fetch(ctx, request.LinkURL)
		if err != nil {
			return models.Post{}, err
		}
		post.LinkURL = request.LinkURL
		post.OGTitle = preview.Title
		post.OGDescription = preview.Description
		post.OGImageURL = preview.ImageURL
	case "gallery":
		enabled, err := s.settings.Bool(ctx, "feature.media_galleries")
		if err != nil {
			return models.Post{}, err
		}
		if !enabled {
			return models.Post{}, errors.New("media galleries are disabled")
		}
		if len(request.Media) < 1 || len(request.Media) > 20 {
			return models.Post{}, errors.New("galleries must contain between 1 and 20 images")
		}
		post.Media = make([]models.PostMedia, 0, len(request.Media))
		for index, media := range request.Media {
			if media.StorageKey == "" || media.URL == "" || !strings.HasPrefix(media.ContentType, "image/") {
				return models.Post{}, errors.New("gallery media entries require a storage key, URL, and image MIME type")
			}
			if clean := path.Clean(media.StorageKey); clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
				return models.Post{}, errors.New("invalid media storage key")
			}
			media.URL, err = s.storage.URL(ctx, media.StorageKey)
			if err != nil {
				return models.Post{}, err
			}
			media.ID, err = NewID()
			if err != nil {
				return models.Post{}, err
			}
			media.Position = index
			post.Media = append(post.Media, media)
		}
	default:
		return models.Post{}, errors.New("post_type must be text, link, or gallery")
	}
	if request.FlairID != "" {
		flairs, err := s.communities.Flairs(ctx, community.Slug, user)
		if err != nil {
			return models.Post{}, err
		}
		valid := false
		for _, flair := range flairs {
			if flair.ID == request.FlairID && flair.Kind == "post" {
				valid = true
				break
			}
		}
		if !valid {
			return models.Post{}, errors.New("invalid post flair")
		}
	}
	if err := s.posts.Create(ctx, post); err != nil {
		return models.Post{}, fmt.Errorf("create post: %w", err)
	}
	return s.posts.Get(ctx, post.ID, user.ID)
}

func (s *PostService) Get(ctx context.Context, postID string, user models.User) (models.Post, error) {
	post, err := s.posts.Get(ctx, postID, user.ID)
	if err != nil {
		return models.Post{}, err
	}
	if _, err := s.communities.Get(ctx, post.CommunitySlug, user); err != nil {
		return models.Post{}, err
	}
	return post, nil
}

func (s *PostService) List(ctx context.Context, filter models.PostListFilter, user models.User) ([]models.Post, error) {
	switch filter.Sort {
	case "", "hot", "new", "top", "controversial":
	default:
		return nil, errors.New("sort must be hot, new, top, or controversial")
	}
	switch filter.TimeRange {
	case "", "all", "hour", "day", "week", "month", "year":
	default:
		return nil, errors.New("time must be hour, day, week, month, year, or all")
	}
	pageSize, err := s.settings.String(ctx, "feed.page_size")
	if err != nil {
		return nil, err
	}
	limit := 25
	_, _ = fmt.Sscan(pageSize, &limit)
	if limit < 1 || limit > 100 {
		limit = 25
	}
	filter.Limit = limit
	filter.ViewerID = user.ID
	if filter.Community != "" {
		if _, err := s.communities.Get(ctx, filter.Community, user); err != nil {
			return nil, err
		}
	}
	return s.posts.List(ctx, filter)
}

func (s *PostService) Vote(ctx context.Context, postID string, direction int, user models.User) (models.Post, error) {
	post, err := s.Get(ctx, postID, user)
	if err != nil {
		return models.Post{}, err
	}
	if post.IsLocked {
		return models.Post{}, ErrPostLocked
	}
	if direction != -1 && direction != 0 && direction != 1 {
		return models.Post{}, errors.New("vote direction must be -1, 0, or 1")
	}
	return s.posts.Vote(ctx, postID, user.ID, direction)
}
