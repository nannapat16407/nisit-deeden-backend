package s3

import (
	"context"
	"fmt"
	"mime/multipart"

	"github.com/nannapat16407/nisit-deeden-backend/configs"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Service interface {
	UploadFile(ctx context.Context, file *multipart.FileHeader, path string) (string, error)
}

type s3Service struct {
	client            *s3.Client
	bucket            string
	region            string
	endpointURL       string
	publicEndpointURL string
}

func ProvideS3Service(appCfg *configs.Config) (S3Service, error) {
	ctx := context.Background()

	region := appCfg.Region
	bucketName := appCfg.BucketName

	if bucketName == "" {
		return nil, fmt.Errorf("AWS_S3_BUCKET is missing in .env file")
	}

	var opts []func(*config.LoadOptions) error
	opts = append(opts,
		config.WithRegion(region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			appCfg.AWS_ACCESS_KEY_ID,
			appCfg.AWS_SECRET_ACCESS_KEY,
			"",
		)),
	)

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("unable to load AWS SDK config: %w", err)
	}

	var s3Opts []func(*s3.Options)
	if appCfg.AWSEndpointURL != "" {
		s3Opts = append(s3Opts, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(appCfg.AWSEndpointURL)
			o.UsePathStyle = true
		})
	}

	return &s3Service{
		client:            s3.NewFromConfig(cfg, s3Opts...),
		bucket:            bucketName,
		region:            region,
		endpointURL:       appCfg.AWSEndpointURL,
		publicEndpointURL: appCfg.AWSPublicEndpointURL,
	}, nil
}

func (s *s3Service) UploadFile(ctx context.Context, file *multipart.FileHeader, path string) (string, error) {
    f, err := file.Open()
    if err != nil {
        return "", fmt.Errorf("failed to open file: %w", err)
    }
    defer f.Close()

    key := path 

    uploader := manager.NewUploader(s.client)
    
    _, err = uploader.Upload(ctx, &s3.PutObjectInput{
        Bucket:      aws.String(s.bucket),
        Key:         aws.String(key),
        Body:        f,
        ContentType: aws.String(file.Header.Get("Content-Type")),
    })

    if err != nil {
        return "", fmt.Errorf("failed to upload to S3: %w", err)
    }

    publicURL := s.publicEndpointURL
    if publicURL == "" {
        publicURL = s.endpointURL
    }

    var location string
    if publicURL != "" {
        location = fmt.Sprintf("%s/%s/%s", publicURL, s.bucket, key)
    } else {
        location = fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.bucket, s.region, key)
    }
    return location, nil
}