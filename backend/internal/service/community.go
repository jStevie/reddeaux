package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
)

var ErrCommunityPermission = errors.New("community moderator permission required")

type CommunityService struct {
	communities repository.CommunityRepository
	settings    *SettingsService
}

func NewCommunities(communities repository.CommunityRepository, settings *SettingsService) *CommunityService {
	return &CommunityService{communities: communities, settings: settings}
}

func (s *CommunityService) Routing(ctx context.Context) (models.RoutingConfig, error) {
	community, err := s.settings.String(ctx, "routing.community_prefix")
	if err != nil {
		return models.RoutingConfig{}, err
	}
	user, err := s.settings.String(ctx, "routing.user_prefix")
	if err != nil {
		return models.RoutingConfig{}, err
	}
	if community == user {
		return models.RoutingConfig{}, errors.New("community and user prefixes must differ")
	}
	return models.RoutingConfig{CommunityPrefix: community, UserPrefix: user}, nil
}

func (s *CommunityService) Create(ctx context.Context, user models.User, request models.CreateCommunityRequest) (models.Community, error) {
	request.Slug = strings.TrimSpace(strings.ToLower(request.Slug))
	request.Name = strings.TrimSpace(request.Name)
	request.Description = strings.TrimSpace(request.Description)
	if err := repository.ValidateCommunitySlug(request.Slug); err != nil {
		return models.Community{}, err
	}
	if len(request.Name) < 2 || len(request.Name) > 80 {
		return models.Community{}, errors.New("community name must be between 2 and 80 characters")
	}
	if len(request.Description) > 1000 {
		return models.Community{}, errors.New("community description must be 1000 characters or fewer")
	}
	if request.Visibility == "" {
		request.Visibility = "public"
	}
	if request.Visibility != "public" && request.Visibility != "private" {
		return models.Community{}, errors.New("visibility must be public or private")
	}
	if len(request.Rules) > 25 {
		return models.Community{}, errors.New("a community may have at most 25 rules")
	}
	communityID, err := NewID()
	if err != nil {
		return models.Community{}, err
	}
	rules := make([]models.CommunityRule, 0, len(request.Rules))
	for position, requestRule := range request.Rules {
		title := strings.TrimSpace(requestRule.Title)
		description := strings.TrimSpace(requestRule.Description)
		if title == "" || len(title) > 120 || len(description) > 1000 {
			return models.Community{}, errors.New("rules require a title up to 120 characters and description up to 1000")
		}
		id, err := NewID()
		if err != nil {
			return models.Community{}, err
		}
		rules = append(rules, models.CommunityRule{
			ID: id, CommunityID: communityID, Position: position + 1, Title: title, Description: description,
		})
	}
	community := models.Community{
		ID: communityID, Slug: request.Slug, Name: request.Name, Description: request.Description, Visibility: request.Visibility,
	}
	if err := s.communities.Create(ctx, community, user.ID, rules); err != nil {
		return models.Community{}, err
	}
	return s.communities.BySlug(ctx, request.Slug, user.ID)
}

func (s *CommunityService) Get(ctx context.Context, slug string, user models.User) (models.Community, error) {
	community, err := s.communities.BySlug(ctx, slug, user.ID)
	if err != nil {
		return models.Community{}, err
	}
	if community.Visibility == "private" && !community.Joined && !hasRole(user, "platform_admin") {
		return models.Community{}, repository.ErrNotFound
	}
	return community, nil
}

func (s *CommunityService) List(ctx context.Context, userID string) ([]models.Community, error) {
	return s.communities.List(ctx, userID, 100)
}

func (s *CommunityService) Join(ctx context.Context, slug string, user models.User) (models.Community, error) {
	community, err := s.communities.BySlug(ctx, slug, user.ID)
	if err != nil {
		return models.Community{}, err
	}
	if community.Visibility == "private" && !community.Joined {
		return models.Community{}, repository.ErrNotFound
	}
	if err := s.communities.Join(ctx, community.ID, user.ID); err != nil {
		return models.Community{}, err
	}
	return s.communities.BySlug(ctx, slug, user.ID)
}

func (s *CommunityService) Leave(ctx context.Context, slug string, user models.User) (models.Community, error) {
	community, err := s.communities.BySlug(ctx, slug, user.ID)
	if err != nil {
		return models.Community{}, err
	}
	if community.Role == "moderator" {
		return models.Community{}, errors.New("a community moderator cannot leave without transferring the role")
	}
	if err := s.communities.Leave(ctx, community.ID, user.ID); err != nil {
		return models.Community{}, err
	}
	return s.communities.BySlug(ctx, slug, user.ID)
}

func (s *CommunityService) Rules(ctx context.Context, slug string, user models.User) ([]models.CommunityRule, error) {
	community, err := s.Get(ctx, slug, user)
	if err != nil {
		return nil, err
	}
	return s.communities.Rules(ctx, community.ID)
}

func (s *CommunityService) ReplaceRules(ctx context.Context, slug string, user models.User, requests []models.RuleRequest) error {
	community, err := s.requireModerator(ctx, slug, user)
	if err != nil {
		return err
	}
	if len(requests) > 25 {
		return errors.New("a community may have at most 25 rules")
	}
	rules := make([]models.CommunityRule, 0, len(requests))
	for index, request := range requests {
		title := strings.TrimSpace(request.Title)
		description := strings.TrimSpace(request.Description)
		if title == "" || len(title) > 120 || len(description) > 1000 {
			return errors.New("rules require a title up to 120 characters and description up to 1000")
		}
		id, err := NewID()
		if err != nil {
			return err
		}
		rules = append(rules, models.CommunityRule{
			ID: id, CommunityID: community.ID, Position: index + 1, Title: title, Description: description,
		})
	}
	return s.communities.ReplaceRules(ctx, community.ID, rules)
}

func (s *CommunityService) Flairs(ctx context.Context, slug string, user models.User) ([]models.Flair, error) {
	community, err := s.Get(ctx, slug, user)
	if err != nil {
		return nil, err
	}
	return s.communities.Flairs(ctx, community.ID)
}

func (s *CommunityService) CreateFlair(ctx context.Context, slug string, user models.User, request models.CreateFlairRequest) (models.Flair, error) {
	community, err := s.requireModerator(ctx, slug, user)
	if err != nil {
		return models.Flair{}, err
	}
	request.Kind = strings.TrimSpace(strings.ToLower(request.Kind))
	request.Label = strings.TrimSpace(request.Label)
	request.Color = strings.TrimSpace(request.Color)
	if request.Kind != "user" && request.Kind != "post" {
		return models.Flair{}, errors.New("flair kind must be user or post")
	}
	enabled, err := s.settings.Bool(ctx, "feature."+request.Kind+"_flairs")
	if err != nil {
		return models.Flair{}, err
	}
	if !enabled {
		return models.Flair{}, errors.New(request.Kind + " flairs are disabled")
	}
	if request.Label == "" || len(request.Label) > 40 {
		return models.Flair{}, errors.New("flair label must be between 1 and 40 characters")
	}
	if len(request.Color) != 7 || request.Color[0] != '#' {
		return models.Flair{}, errors.New("flair color must be a six-digit hex color")
	}
	for _, char := range request.Color[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", char) {
			return models.Flair{}, fmt.Errorf("invalid flair color %q", request.Color)
		}
	}
	id, err := NewID()
	if err != nil {
		return models.Flair{}, err
	}
	flair := models.Flair{
		ID: id, CommunityID: community.ID, Kind: request.Kind, Label: request.Label, Color: request.Color, Position: request.Position,
	}
	if err := s.communities.CreateFlair(ctx, flair); err != nil {
		return models.Flair{}, err
	}
	return flair, nil
}

func (s *CommunityService) AssignUserFlair(ctx context.Context, slug, flairID string, user models.User) error {
	enabled, err := s.settings.Bool(ctx, "feature.user_flairs")
	if err != nil {
		return err
	}
	if !enabled {
		return errors.New("user flairs are disabled")
	}
	community, err := s.Get(ctx, slug, user)
	if err != nil {
		return err
	}
	return s.communities.AssignUserFlair(ctx, community.ID, user.ID, flairID)
}

func (s *CommunityService) requireModerator(ctx context.Context, slug string, user models.User) (models.Community, error) {
	community, err := s.Get(ctx, slug, user)
	if err != nil {
		return models.Community{}, err
	}
	if community.Role != "moderator" && !hasRole(user, "platform_admin") {
		return models.Community{}, ErrCommunityPermission
	}
	return community, nil
}

func hasRole(user models.User, role string) bool {
	for _, candidate := range user.Roles {
		if candidate == role {
			return true
		}
	}
	return false
}
