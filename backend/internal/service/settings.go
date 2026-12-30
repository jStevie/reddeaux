package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/provider/secret"
	"github.com/reddeaux/reddeaux/internal/repository"
)

const settingsCacheTTL = 30 * time.Second

type PublicSetting struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	Secret    bool      `json:"secret"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type SettingUpdate struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type SettingsService struct {
	repository repository.SettingsRepository
	cache      cache.Provider
	cipher     secret.Cipher
}

func NewSettings(repository repository.SettingsRepository, cacheProvider cache.Provider, cipher secret.Cipher) *SettingsService {
	return &SettingsService{repository: repository, cache: cacheProvider, cipher: cipher}
}

func (s *SettingsService) List(ctx context.Context) ([]PublicSetting, error) {
	settings, err := s.repository.List(ctx)
	if err != nil {
		return nil, err
	}
	public := make([]PublicSetting, 0, len(settings))
	for _, setting := range settings {
		value := setting.Value
		if setting.IsSecret {
			if value != "" {
				value = "configured"
			}
		}
		public = append(public, PublicSetting{
			Key:       setting.Key,
			Value:     value,
			Secret:    setting.IsSecret,
			UpdatedAt: setting.UpdatedAt,
		})
	}
	return public, nil
}

func (s *SettingsService) Update(ctx context.Context, updates []SettingUpdate) error {
	seen := make(map[string]struct{}, len(updates))
	prepared := make([]repository.Setting, 0, len(updates))
	for _, update := range updates {
		key := strings.TrimSpace(update.Key)
		if key == "" {
			return errors.New("setting key is required")
		}
		secretSetting, ok := allowedSettings[key]
		if !ok {
			return fmt.Errorf("unknown setting %q", key)
		}
		if _, duplicate := seen[key]; duplicate {
			return fmt.Errorf("duplicate setting %q", key)
		}
		seen[key] = struct{}{}
		value := strings.TrimSpace(update.Value)
		if err := validateSetting(key, value); err != nil {
			return err
		}
		if secretSetting {
			if value == "" || value == "configured" {
				continue
			}
			if !s.cipher.Enabled() {
				return secret.ErrEncryptionKey
			}
			encrypted, err := s.cipher.Encrypt(value)
			if err != nil {
				return err
			}
			value = encrypted
		}
		prepared = append(prepared, repository.Setting{Key: key, Value: value, IsSecret: secretSetting})
	}
	routeValues := map[string]string{}
	for _, setting := range prepared {
		routeValues[setting.Key] = setting.Value
	}
	for _, key := range []string{"routing.community_prefix", "routing.user_prefix"} {
		if routeValues[key] == "" {
			value, err := s.String(ctx, key)
			if err != nil {
				return err
			}
			routeValues[key] = value
		}
	}
	if routeValues["routing.community_prefix"] == routeValues["routing.user_prefix"] {
		return errors.New("routing prefixes must be different")
	}
	if len(prepared) == 0 {
		return nil
	}
	if err := s.repository.UpsertMany(ctx, prepared); err != nil {
		return fmt.Errorf("update settings: %w", err)
	}
	for _, setting := range prepared {
		if err := s.cache.Delete(ctx, cacheKey(setting.Key)); err != nil {
			return fmt.Errorf("invalidate setting %s: %w", setting.Key, err)
		}
	}
	return nil
}

func (s *SettingsService) String(ctx context.Context, key string) (string, error) {
	if value, found, err := s.cache.Get(ctx, cacheKey(key)); err == nil && found {
		return value, nil
	} else if err != nil {
		return "", err
	}
	setting, err := s.repository.Get(ctx, key)
	if err != nil {
		return "", err
	}
	value := setting.Value
	if setting.IsSecret && value != "" {
		value, err = s.cipher.Decrypt(value)
		if err != nil {
			return "", err
		}
		return value, nil
	}
	if err := s.cache.Set(ctx, cacheKey(key), value, settingsCacheTTL); err != nil {
		return "", err
	}
	return value, nil
}

func (s *SettingsService) Bool(ctx context.Context, key string) (bool, error) {
	value, err := s.String(ctx, key)
	if err != nil {
		return false, err
	}
	return strconv.ParseBool(value)
}

var allowedSettings = map[string]bool{
	"branding.name":                      false,
	"auth.local.enabled":                 false,
	"auth.public_registration":           false,
	"auth.oidc.enabled":                  false,
	"auth.oidc.provider":                 false,
	"auth.oidc.issuer":                   false,
	"auth.oidc.client_id":                false,
	"auth.oidc.client_secret":            true,
	"auth.oidc.redirect_url":             false,
	"auth.github.enabled":                false,
	"auth.github.client_id":              false,
	"auth.github.client_secret":          true,
	"auth.github.redirect_url":           false,
	"auth.ecosystem.enabled":             false,
	"auth.ecosystem.issuer":              false,
	"auth.ecosystem.audience":            false,
	"auth.ecosystem.jwks_url":            false,
	"auth.ecosystem.introspection_url":   false,
	"auth.ecosystem.introspection_token": true,
	"auth.cookie.domain":                 false,
	"routing.community_prefix":           false,
	"routing.user_prefix":                false,
	"feature.user_flairs":                false,
	"feature.post_flairs":                false,
	"storage.driver":                     false,
	"storage.bucket":                     false,
	"storage.region":                     false,
	"storage.endpoint":                   false,
	"storage.access_key":                 true,
	"storage.secret_key":                 true,
	"storage.max_upload_bytes":           false,
	"storage.allowed_mime":               false,
	"feature.media_galleries":            false,
	"feature.polls":                      false,
	"feed.page_size":                     false,
	"feature.chat":                       false,
	"chat.dm_policy":                     false,
	"chat.max_message_length":            false,
}

func cacheKey(key string) string {
	return "settings:" + key
}

func validateSetting(key, value string) error {
	switch key {
	case "branding.name":
		if value == "" || len(value) > 100 {
			return errors.New("branding.name must contain between 1 and 100 characters")
		}
	case "auth.local.enabled",
		"auth.public_registration",
		"auth.oidc.enabled",
		"auth.github.enabled",
		"auth.ecosystem.enabled":
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("%s must be true or false", key)
		}
	case "auth.oidc.issuer",
		"auth.oidc.redirect_url",
		"auth.github.redirect_url",
		"auth.ecosystem.jwks_url",
		"auth.ecosystem.introspection_url",
		"storage.endpoint":
		if value == "" {
			return nil
		}
		parsed, err := url.ParseRequestURI(value)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return fmt.Errorf("%s must be an absolute HTTP(S) URL", key)
		}
	case "routing.community_prefix", "routing.user_prefix":
		if !prefixPattern.MatchString(value) {
			return fmt.Errorf("%s must contain 1-16 lowercase letters, numbers, underscores, hyphens, or @", key)
		}
	case "feature.user_flairs", "feature.post_flairs", "feature.media_galleries", "feature.polls", "feature.chat":
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("%s must be true or false", key)
		}
	case "storage.driver":
		switch value {
		case "local", "s3", "r2", "minio":
		default:
			return errors.New("storage.driver must be local, s3, r2, or minio")
		}
	case "storage.max_upload_bytes":
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed < 1 || parsed > 100<<20 {
			return errors.New("storage.max_upload_bytes must be between 1 and 104857600")
		}
	case "storage.allowed_mime":
		for _, mediaType := range strings.Split(value, ",") {
			mediaType = strings.TrimSpace(mediaType)
			if !strings.Contains(mediaType, "/") || strings.ContainsAny(mediaType, " \t\r\n") {
				return errors.New("storage.allowed_mime must be a comma-separated MIME type list")
			}
		}
	case "feed.page_size":
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 5 || parsed > 100 {
			return errors.New("feed.page_size must be between 5 and 100")
		}
	case "chat.dm_policy":
		if value != "everyone" && value != "shared_community" {
			return errors.New("chat.dm_policy must be everyone or shared_community")
		}
	case "chat.max_message_length":
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 10000 {
			return errors.New("chat.max_message_length must be between 1 and 10000")
		}
	case "auth.cookie.domain":
		if strings.ContainsAny(value, "/: \t\r\n") {
			return errors.New("auth.cookie.domain must be a hostname without a scheme, port, or path")
		}
	}
	return nil
}

var prefixPattern = regexp.MustCompile(`^[a-z0-9_-]{1,16}$|^@$`)
