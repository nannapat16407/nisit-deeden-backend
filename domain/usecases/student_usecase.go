package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"strconv"
	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/s3"
	"github.com/google/uuid"
)

type StudentUseCase struct {
    repo     repositories.StudentRepository
    userRepo repositories.UserRepository
    s3       s3.S3Service
    request  repositories.RequestRepository
    sdRepo   repositories.SDRepository
}

func ProvideStudentUseCase(
    repo repositories.StudentRepository, 
    userRepo repositories.UserRepository,
    s3 s3.S3Service,
    request repositories.RequestRepository,
    sdRepo repositories.SDRepository,
) *StudentUseCase {
    return &StudentUseCase{
        repo:     repo, 
        userRepo: userRepo,
        s3:       s3,
        request:  request,
        sdRepo:   sdRepo,
    }
}

func (u *StudentUseCase) GetAvailableAwards(ctx context.Context, userID uuid.UUID) ([]*models.Award, error) {
	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	deptID, _ := strconv.Atoi(user.RefID)

	campusID, err := u.repo.GetStudentCampusID(ctx, deptID)
	if err != nil {
		return nil, err
	}

	return u.repo.FindAwardsByCampus(ctx, campusID)
}

func (u *StudentUseCase) SubmitApplication(
    ctx context.Context, 
    userID uuid.UUID, 
    req requests.CreateApplicationRequest,
) (*models.Request, error) {
    exists, _ := u.repo.ExistsByOwnerAndAward(ctx, userID, req.AwardID)
    if exists { return nil, errors.New("คุณได้ยื่นคำร้องสำหรับทุนนี้ไปแล้ว") }

    user, _ := u.userRepo.GetUserByID(ctx, userID)
    
    award, err := u.sdRepo.GetAwardByID(ctx, req.AwardID)
    if err != nil { return nil, errors.New("ไม่พบข้อมูลทุน") }

    var requirements []requests.AwardRequirement
    if err := json.Unmarshal([]byte(award.RequirementJSON), &requirements); err != nil {
        return nil, fmt.Errorf("award configuration error: %v", err)
    }

    requestID := uuid.New()
    var attachments []models.Attachment

    for _, config := range requirements {
        file, ok := req.Files[config.Label]
        
        if !ok && config.Required {
            return nil, fmt.Errorf("กรุณาอัปโหลดไฟล์: %s", config.Label)
        }

        if ok {
            uploadPath := fmt.Sprintf("applications/%s/%s/%s", 
                requestID.String(), config.Label, file.Filename)
            
            fileURL, err := u.s3.UploadFile(ctx, file, uploadPath)
            if err != nil { return nil, err }

            attachments = append(attachments, models.Attachment{
                RequestID:    requestID,
                AttachmentID: uuid.New(),
                FileType:     file.Header.Get("Content-Type"),
                FileURL:      fileURL,
                Label:        config.Label,
                CreatedAt:    time.Now(),
            })
        }
    }

    deptID, _ := strconv.Atoi(user.RefID)
    application := &models.Request{
        RequestID:    requestID,
        CampusID:     req.CampusID,
        RequestOwner: userID,
        CreatedAt:    time.Now(),
        AwardID:      req.AwardID,
        Status:       models.StatusPendingHead,
        Attachments:  attachments,
    }

    if err := u.repo.CreateRequestWithAttachments(ctx, application, attachments, deptID); err != nil {
        return nil, err
    }

    return application, nil
}

func (u *StudentUseCase) GetMyApplications(ctx context.Context, userID uuid.UUID) ([]*models.Request, error) {
	return u.repo.FindRequestsByOwner(ctx, userID)
}

func (u *StudentUseCase) GetStudentProfile(ctx context.Context, userID uuid.UUID) (*responses.StudentProfileResponse, error) {
    user, err := u.userRepo.GetUserByID(ctx, userID)
    if err != nil {
        return nil, err
    }

    studentYear := 0
    if len(user.Username) >= 3 {
        entryYearStr := user.Username[1:3]
        entryYearShort, _ := strconv.Atoi(entryYearStr)
        admissionBE := 2500 + entryYearShort
        currentAD := time.Now().Year()
        currentBE := currentAD + 543
        studentYear = currentBE - admissionBE
    }

    dept, err := u.repo.GetDepartmentByRefID(ctx, user.RefID)
    if err != nil {
        return nil, fmt.Errorf("could not find department info for ref_id: %s", user.RefID)
    }

    return &responses.StudentProfileResponse{
        Prefix:         user.Prefix,
        Username:       user.Username,
        Fname:          user.Fname,
        Lname:          user.Lname,
        Year:           studentYear,
        CampusID:       dept.Faculty.CampusID,
        FacultyName:    dept.Faculty.FacultyName,
        DepartmentName: dept.DepartmentName,
    }, nil
}

func (u *StudentUseCase) IsStudentAppliedInPeriod(ctx context.Context, userID uuid.UUID, periodID uuid.UUID) (bool, error) {
    return u.request.CheckStudentAppliedInPeriod(ctx, userID, periodID)
}

func (u *StudentUseCase) GetCurrentPeriodAwards(ctx context.Context, userID uuid.UUID) (*responses.PeriodAwardsResponse, error) {
    campusID, _ := u.userRepo.GetCampusIDByUserID(ctx, userID)
    period, err := u.sdRepo.GetCurrentPeriodWithAwards(ctx, campusID)
    if err != nil {
        return nil, errors.New("ไม่มีช่วงเวลาการสมัครที่เปิดอยู่ในขณะนี้")
    }

    awardResponses := make([]responses.AwardResponse, 0)
    for _, a := range period.Awards {
        awardResponses = append(awardResponses, responses.AwardResponse{
            AwardID:         a.AwardID.String(),
            AwardName:       a.AwardName,
            AwardType:       a.AwardType,
            Description:     a.Description,
            IsActive:        a.IsActive,
            AcademicYear:    period.AcademicYear,
            Semester:        period.Semester,
            TemplateFileURL: a.TemplateFileURL,
        })
    }

    return &responses.PeriodAwardsResponse{
        PeriodID: period.PeriodID.String(),
        Awards:   awardResponses,
    }, nil
}

func (u *StudentUseCase) ResubmitDocuments(ctx context.Context, userID uuid.UUID, requestID uuid.UUID, files []*multipart.FileHeader) error {
    request, err := u.request.FindRequestByID(ctx, requestID)
    if err != nil {
        return err
    }
    if request.RequestOwner != userID {
        return errors.New("คุณไม่มีสิทธิ์แก้ไขคำร้องนี้")
    }
    if request.Status != "NEEDS_DOCS" {
        return errors.New("คำร้องนี้ไม่ได้อยู่ในสถานะที่ต้องส่งเอกสารเพิ่ม")
    }

    var attachments []models.Attachment
    for _, fileHeader := range files {
        fileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), fileHeader.Filename)
        uploadPath := fmt.Sprintf("applications/%s/additional/%s", requestID.String(), fileName)

        fileURL, err := u.s3.UploadFile(ctx, fileHeader, uploadPath)
        if err != nil {
            return fmt.Errorf("failed to upload file %s: %v", fileHeader.Filename, err)
        }

        attachments = append(attachments, models.Attachment{
            RequestID:    requestID,
            AttachmentID: uuid.New(),
            FileType:     fileHeader.Header.Get("Content-Type"),
            FileURL:      fileURL,
            CreatedAt:    time.Now(),
        })
    }

    return u.request.UpdateResubmitRequest(ctx, requestID, attachments, userID)
}