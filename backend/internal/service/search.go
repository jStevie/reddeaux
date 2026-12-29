package service

import (
	"context"
	"errors"
	"strings"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
)

type SearchService struct {
	search   repository.SearchRepository
	settings *SettingsService
}

func NewSearch(search repository.SearchRepository, settings *SettingsService) *SearchService {
	return &SearchService{search: search, settings: settings}
}

func (s *SearchService) Search(ctx context.Context, query, viewerID string) ([]models.SearchResult, error) {
	query = strings.TrimSpace(query)
	if len(query) < 2 || len(query) > 100 {
		return nil, errors.New("search query must be between 2 and 100 characters")
	}
	results, err := s.search.Search(ctx, query, viewerID, 8)
	if err != nil {
		return nil, err
	}
	routing, err := getRouting(s.settings, ctx)
	if err != nil {
		return nil, err
	}
	for index := range results {
		switch results[index].Type {
		case "community":
			results[index].URL = "/" + routing.CommunityPrefix + "/" + results[index].CommunitySlug
		case "user":
			if routing.UserPrefix == "@" {
				results[index].URL = "/@" + results[index].Title
			} else {
				results[index].URL = "/" + routing.UserPrefix + "/" + results[index].Title
			}
		}
	}
	return results, nil
}

func getRouting(settings *SettingsService, ctx context.Context) (models.RoutingConfig, error) {
	community, err := settings.String(ctx, "routing.community_prefix")
	if err != nil {
		return models.RoutingConfig{}, err
	}
	user, err := settings.String(ctx, "routing.user_prefix")
	if err != nil {
		return models.RoutingConfig{}, err
	}
	return models.RoutingConfig{CommunityPrefix: community, UserPrefix: user}, nil
}
