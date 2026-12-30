package storage

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Object struct {
	Key         string `json:"key"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
}

type Provider interface {
	Put(context.Context, string, io.Reader, int64, string) error
	Open(context.Context, string) (io.ReadCloser, string, error)
	Delete(context.Context, string) error
	URL(context.Context, string) (string, error)
	Name() string
}

type Config struct {
	Driver     string
	LocalRoot  string
	Bucket     string
	Region     string
	Endpoint   string
	AccessKey  string
	SecretKey  string
	PublicBase string
}

func Open(ctx context.Context, config Config) (Provider, error) {
	switch config.Driver {
	case "local":
		if config.LocalRoot == "" {
			return nil, fmt.Errorf("local storage root is required")
		}
		return &local{root: config.LocalRoot, publicBase: config.PublicBase}, nil
	case "s3", "r2", "minio":
		return newS3(ctx, config)
	default:
		return nil, fmt.Errorf("unsupported storage driver %q", config.Driver)
	}
}

type local struct {
	root       string
	publicBase string
}

func (p *local) Put(_ context.Context, key string, reader io.Reader, _ int64, _ string) error {
	path, err := p.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create media directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return fmt.Errorf("create media object: %w", err)
	}
	defer file.Close()
	if _, err := io.Copy(file, reader); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write media object: %w", err)
	}
	return file.Close()
}

func (p *local) Open(_ context.Context, key string) (io.ReadCloser, string, error) {
	path, err := p.path(key)
	if err != nil {
		return nil, "", err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	contentType := mime.TypeByExtension(filepath.Ext(path))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return file, contentType, nil
}

func (p *local) Delete(_ context.Context, key string) error {
	path, err := p.path(key)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

func (p *local) URL(_ context.Context, key string) (string, error) {
	parts := strings.Split(key, "/")
	for index := range parts {
		parts[index] = url.PathEscape(parts[index])
	}
	base := strings.TrimRight(p.publicBase, "/")
	return base + "/" + strings.Join(parts, "/"), nil
}

func (p *local) Name() string { return "local" }

func (p *local) path(key string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(key))
	if clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe storage key")
	}
	return filepath.Join(p.root, clean), nil
}

type s3Provider struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
	driver  string
}

func newS3(ctx context.Context, config Config) (Provider, error) {
	if config.Bucket == "" {
		return nil, fmt.Errorf("%s bucket is required", config.Driver)
	}
	loadOptions := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(config.Region),
	}
	if config.AccessKey != "" || config.SecretKey != "" {
		if config.AccessKey == "" || config.SecretKey == "" {
			return nil, fmt.Errorf("%s access key and secret key must both be configured", config.Driver)
		}
		loadOptions = append(loadOptions, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(config.AccessKey, config.SecretKey, "")))
	}
	awsConfig, err := awsconfig.LoadDefaultConfig(ctx, loadOptions...)
	if err != nil {
		return nil, fmt.Errorf("load %s configuration: %w", config.Driver, err)
	}
	usePathStyle := config.Driver == "r2" || config.Driver == "minio" || config.Endpoint != ""
	client := s3.NewFromConfig(awsConfig, func(options *s3.Options) {
		options.UsePathStyle = usePathStyle
		if config.Endpoint != "" {
			options.BaseEndpoint = aws.String(config.Endpoint)
		}
	})
	provider := &s3Provider{
		client: client, presign: s3.NewPresignClient(client), bucket: config.Bucket, driver: config.Driver,
	}
	if config.Driver == "minio" {
		_, headErr := client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(config.Bucket)})
		if headErr != nil {
			_, createErr := client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(config.Bucket)})
			if createErr != nil && !strings.Contains(createErr.Error(), "BucketAlready") {
				return nil, fmt.Errorf("create MinIO bucket: %w", createErr)
			}
		}
	}
	return provider, nil
}

func (p *s3Provider) Put(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
	_, err := p.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(p.bucket), Key: aws.String(key), Body: reader,
		ContentLength: aws.Int64(size), ContentType: aws.String(contentType),
	})
	return err
}

func (p *s3Provider) Open(ctx context.Context, key string) (io.ReadCloser, string, error) {
	output, err := p.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(p.bucket), Key: aws.String(key)})
	if err != nil {
		return nil, "", err
	}
	return output.Body, aws.ToString(output.ContentType), nil
}

func (p *s3Provider) Delete(ctx context.Context, key string) error {
	_, err := p.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(p.bucket), Key: aws.String(key)})
	return err
}

func (p *s3Provider) URL(ctx context.Context, key string) (string, error) {
	request, err := p.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(p.bucket), Key: aws.String(key),
	}, s3.WithPresignExpires(15*time.Minute))
	if err != nil {
		return "", err
	}
	return request.URL, nil
}

func (p *s3Provider) Name() string { return p.driver }
