package s3

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"mime/multipart"
	"strings"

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

// minimal valid PDF (blank page)
var placeholderPDF = []byte("%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 612 792]>>endobj\nxref\n0 4\n0000000000 65535 f \n0000000009 00000 n \n0000000052 00000 n \n0000000101 00000 n \ntrailer<</Size 4/Root 1 0 R>>\nstartxref\n176\n%%EOF\n")

// placeholderPaths lists all S3 keys that must exist for the app to work.
// These correspond to URLs referenced in the database seeder.
var placeholderPaths = []string{
	// award templates
	"awards/templates/academic-excellence.pdf",
	"awards/templates/science-activity.pdf",
	"awards/templates/basic-research.pdf",
	"awards/templates/academic-excellence-2567.pdf",
	"awards/templates/science-skill-development.pdf",
	"awards/templates/outstanding-project.pdf",
	"awards/templates/behavior-award.pdf",
	"awards/templates/innovation-award.pdf",
	"awards/templates/science-youth-leader.pdf",
	"awards/templates/creative-innovation.pdf",
	"awards/templates/young-researcher.pdf",
	// period committee/president files
	"periods/committee/committee-approval.pdf",
	"periods/committee/committee-current-approval.pdf",
	"periods/president/president-approval.pdf",
	// sample attachment
	"samples/General-Request.pdf",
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

	client := s3.NewFromConfig(cfg, s3Opts...)

	svc := &s3Service{
		client:            client,
		bucket:            bucketName,
		region:            region,
		endpointURL:       appCfg.AWSEndpointURL,
		publicEndpointURL: appCfg.AWSPublicEndpointURL,
	}

	if err := svc.ensureBucket(ctx); err != nil {
		return nil, fmt.Errorf("failed to ensure bucket %q exists: %w", bucketName, err)
	}

	if err := svc.setPublicReadPolicy(ctx); err != nil {
		log.Printf("⚠️ Failed to set public read policy on bucket %q: %v", bucketName, err)
	}

	svc.seedPlaceholders(ctx)

	return svc, nil
}

func (s *s3Service) ensureBucket(ctx context.Context) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(s.bucket),
	})
	if err == nil {
		log.Printf("📦 S3 bucket %q already exists", s.bucket)
		return nil
	}

	log.Printf("📦 S3 bucket %q not found, creating...", s.bucket)
	_, err = s.client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(s.bucket),
	})
	if err != nil {
		return fmt.Errorf("create bucket failed: %w", err)
	}

	log.Printf("✅ S3 bucket %q created successfully", s.bucket)
	return nil
}

func (s *s3Service) setPublicReadPolicy(ctx context.Context) error {
	policy := fmt.Sprintf(`{
		"Version": "2012-10-17",
		"Statement": [{
			"Effect": "Allow",
			"Principal": {"AWS": ["*"]},
			"Action": ["s3:GetObject"],
			"Resource": ["arn:aws:s3:::%s/*"]
		}]
	}`, s.bucket)

	_, err := s.client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(s.bucket),
		Policy: aws.String(policy),
	})
	if err != nil {
		return err
	}

	log.Printf("🔓 Bucket %q set to public read", s.bucket)
	return nil
}

func (s *s3Service) seedPlaceholders(ctx context.Context) {
	var created, skipped int
	for _, key := range placeholderPaths {
		_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
			Bucket: aws.String(s.bucket),
			Key:    aws.String(key),
		})
		if err == nil {
			skipped++
			continue
		}

		_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(s.bucket),
			Key:         aws.String(key),
			Body:        bytes.NewReader(placeholderPDF),
			ContentType: aws.String("application/pdf"),
		})
		if err != nil {
			log.Printf("⚠️ Failed to seed placeholder %s: %v", key, err)
			continue
		}
		created++
	}
	if created > 0 || skipped > 0 {
		log.Printf("📄 Placeholder files: %d created, %d already exist", created, skipped)
	}
}

func (s *s3Service) UploadFile(ctx context.Context, file *multipart.FileHeader, path string) (string, error) {
	f, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	key := path

	contentType := file.Header.Get("Content-Type")
	if contentType == "" || strings.HasPrefix(contentType, "application/octet-stream") {
		contentType = "application/pdf"
	}

	uploader := manager.NewUploader(s.client)

	_, err = uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        f,
		ContentType: aws.String(contentType),
	})

	if err != nil {
		log.Printf("❌ S3 upload failed: bucket=%s key=%s error=%v", s.bucket, key, err)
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

	log.Printf("✅ S3 upload success: %s", location)
	return location, nil
}
