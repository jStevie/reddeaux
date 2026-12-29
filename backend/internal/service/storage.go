package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/provider/storage"
)

var ErrUploadTooLarge = errors.New("upload exceeds configured size limit")
var ErrMIMEType = errors.New("upload MIME type is not allowed")

type StorageService struct {
	settings   *SettingsService
	localRoot  string
	publicBase string
}

func NewStorage(settings *SettingsService, localRoot, publicBase string) *StorageService {
	return &StorageService{settings: settings, localRoot: localRoot, publicBase: publicBase}
}

func (s *StorageService) Upload(ctx context.Context, reader io.Reader, declaredSize int64, _ string) (storage.Object, error) {
	max, err := s.maxBytes(ctx)
	if err != nil {
		return storage.Object{}, err
	}
	if declaredSize > max {
		return storage.Object{}, ErrUploadTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(reader, max+1))
	if err != nil {
		return storage.Object{}, fmt.Errorf("read upload: %w", err)
	}
	if int64(len(data)) > max {
		return storage.Object{}, ErrUploadTooLarge
	}
	contentType := http.DetectContentType(data)
	allowed, err := s.allowedMIME(ctx)
	if err != nil {
		return storage.Object{}, err
	}
	if _, ok := allowed[contentType]; !ok {
		return storage.Object{}, ErrMIMEType
	}
	key, err := NewID()
	if err != nil {
		return storage.Object{}, err
	}
	key = time.Now().UTC().Format("2006/01") + "/" + key + extension(contentType)
	provider, err := s.provider(ctx)
	if err != nil {
		return storage.Object{}, err
	}
	if err := provider.Put(ctx, key, bytes.NewReader(data), int64(len(data)), contentType); err != nil {
		return storage.Object{}, err
	}
	objectURL, err := provider.URL(ctx, key)
	if err != nil {
		_ = provider.Delete(ctx, key)
		return storage.Object{}, err
	}
	return storage.Object{Key: key, ContentType: contentType, Size: int64(len(data)), URL: objectURL}, nil
}

func (s *StorageService) Open(ctx context.Context, key string) (io.ReadCloser, string, error) {
	provider, err := s.provider(ctx)
	if err != nil {
		return nil, "", err
	}
	return provider.Open(ctx, key)
}

func (s *StorageService) URL(ctx context.Context, key string) (string, error) {
	provider, err := s.provider(ctx)
	if err != nil {
		return "", err
	}
	return provider.URL(ctx, key)
}

func (s *StorageService) provider(ctx context.Context) (storage.Provider, error) {
	driver, err := s.settings.String(ctx, "storage.driver")
	if err != nil {
		return nil, err
	}
	accessKey, err := s.settings.String(ctx, "storage.access_key")
	if err != nil {
		return nil, err
	}
	secretKey, err := s.settings.String(ctx, "storage.secret_key")
	if err != nil {
		return nil, err
	}
	bucket, err := s.settings.String(ctx, "storage.bucket")
	if err != nil {
		return nil, err
	}
	region, err := s.settings.String(ctx, "storage.region")
	if err != nil {
		return nil, err
	}
	endpoint, err := s.settings.String(ctx, "storage.endpoint")
	if err != nil {
		return nil, err
	}
	return storage.Open(ctx, storage.Config{
		Driver:     driver,
		LocalRoot:  s.localRoot,
		PublicBase: s.publicBase,
		Bucket:     bucket,
		Region:     region,
		Endpoint:   endpoint,
		AccessKey:  accessKey,
		SecretKey:  secretKey,
	})
}

func (s *StorageService) maxBytes(ctx context.Context) (int64, error) {
	value, err := s.settings.String(ctx, "storage.max_upload_bytes")
	if err != nil {
		return 0, err
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 1 {
		return 0, errors.New("storage.max_upload_bytes must be a positive integer")
	}
	return parsed, nil
}

func (s *StorageService) allowedMIME(ctx context.Context) (map[string]struct{}, error) {
	value, err := s.settings.String(ctx, "storage.allowed_mime")
	if err != nil {
		return nil, err
	}
	allowed := make(map[string]struct{})
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(strings.ToLower(item))
		if item != "" {
			allowed[item] = struct{}{}
		}
	}
	if len(allowed) == 0 {
		return nil, errors.New("storage.allowed_mime must contain at least one MIME type")
	}
	return allowed, nil
}

func extension(contentType string) string {
	switch contentType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	default:
		return ".bin"
	}
}
