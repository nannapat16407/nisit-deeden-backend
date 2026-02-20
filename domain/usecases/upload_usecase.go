package usecases

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"time"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/s3"
	"github.com/google/uuid"
)

type UploadUseCase struct {
	periodRepo repositories.PeriodRepository
	s3Service  s3.S3Service
}

func ProvideUploadUseCase(periodRepo repositories.PeriodRepository, s3Service s3.S3Service) *UploadUseCase {
	return &UploadUseCase{
		periodRepo: periodRepo,
		s3Service:  s3Service,
	}
}

func (u *UploadUseCase) UploadPeriodFile(ctx context.Context, periodID uuid.UUID, file *multipart.FileHeader, fileType string) (string, error) {
    var folder, dbField string
    if fileType == "committee" {
        folder = "reports/committee"
        dbField = "committee_file_url"
    } else {
        folder = "announcements/president"
        dbField = "president_file_url"
    }

    fullPath := fmt.Sprintf("%s/%s_%d%s", folder, periodID, time.Now().Unix(), filepath.Ext(file.Filename))

    fileURL, err := u.s3Service.UploadFile(ctx, file, fullPath)
    if err != nil {
        return "", fmt.Errorf("อัปโหลดไฟล์ขึ้น S3 ไม่สำเร็จ: %w", err)
    }

    if err := u.periodRepo.UpdateFilePath(ctx, periodID, dbField, fileURL); err != nil {
        return "", err
    }

    return fileURL, nil
}