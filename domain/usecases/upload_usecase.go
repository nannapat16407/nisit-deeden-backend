package usecases

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"time"

	"github.com/nannapat16407/nisit-deeden-backend/domain/repositories"
	"github.com/nannapat16407/nisit-deeden-backend/internal/infrastructure/s3"
	"github.com/google/uuid"
)

type UploadUseCase struct {
	periodRepo repositories.PeriodRepository
	requestRepo repositories.RequestRepository
	s3Service  s3.S3Service
}

func ProvideUploadUseCase(periodRepo repositories.PeriodRepository, requestRepo repositories.RequestRepository, s3Service s3.S3Service) *UploadUseCase {
	return &UploadUseCase{
		periodRepo: periodRepo,
		requestRepo: requestRepo,
		s3Service:  s3Service,
	}
}

func (u *UploadUseCase) UploadPeriodFile(ctx context.Context, periodID uuid.UUID, file *multipart.FileHeader, fileType string, userID uuid.UUID) (string, error) {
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

    if fileType == "president" {
        err := u.requestRepo.UpdatePresidentStatusByPeriod(ctx, periodID, "PENDING_PRESIDENT", "COMPLETED", userID, "อนุมัติโดยอธิการบดี")
        if err != nil {
            return "", fmt.Errorf("อัปโหลดไฟล์สำเร็จแต่ไม่สามารถอัปเดตสถานะใบคำร้องได้: %w", err)
        }
    }

    return fileURL, nil
}
