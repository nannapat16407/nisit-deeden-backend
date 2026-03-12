package usecases

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/s3"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RequestUseCase struct {
    repo     repositories.RequestRepository
    userRepo repositories.UserRepository
    s3       s3.S3Service
	campusRepo repositories.CampusRepository
	facultyRepo repositories.FacultyRepository
	deptRepo repositories.DepartmentRepository
    periodRepo repositories.PeriodRepository
}

func ProvideRequestUseCase(repo repositories.RequestRepository, userRepo repositories.UserRepository, s3 s3.S3Service, campusRepo repositories.CampusRepository, facultyRepo repositories.FacultyRepository, deptRepo repositories.DepartmentRepository, periodRepo repositories.PeriodRepository) *RequestUseCase {
	return &RequestUseCase{repo: repo, userRepo: userRepo, s3: s3, campusRepo: campusRepo, facultyRepo: facultyRepo, deptRepo: deptRepo, periodRepo: periodRepo}
}

func (u *RequestUseCase) ReviewRequest(ctx context.Context, userID uuid.UUID, requestID uuid.UUID, dto requests.ReviewRequest) error {
    approver, _ := u.userRepo.GetUserByID(ctx, userID)
    request, _ := u.repo.GetByID(ctx, requestID)

    var nextStatus models.RequestStatus

    switch approver.Role.RoleName {
    case "DEPARTMENT_HEAD":
        if request.Status != models.StatusPendingHead { return errors.New("ไม่อยู่ในขั้นตอนของหัวหน้าภาค") }
        if dto.Action == "approve" { nextStatus = models.StatusPendingViceDean } else { nextStatus = models.StatusRejectedHead }

    case "VICE_DEAN":
        if request.Status != models.StatusPendingViceDean { return errors.New("ไม่อยู่ในขั้นตอนของรองคณบดี") }
        if dto.Action == "approve" { nextStatus = models.StatusPendingDean } else { nextStatus = models.StatusRejectedViceDean }

    case "DEAN":
        if request.Status != models.StatusPendingDean { return errors.New("ไม่อยู่ในขั้นตอนของคณบดี") }
        if dto.Action == "approve" { nextStatus = models.StatusPendingSD } else { nextStatus = models.StatusRejectedDean }

    default:
        return errors.New("ท่านไม่มีสิทธิ์ในการพิจารณาคำร้องนี้")
    }

    return u.repo.UpdateStatusWithLog(ctx, requestID, nextStatus, userID, dto.Comment)
}

func (u *RequestUseCase) DeanReviewRequest(ctx context.Context, userID uuid.UUID, requestID uuid.UUID, dto requests.DeanReviewRequest) error {
    approver, _ := u.userRepo.GetUserByID(ctx, userID)
    request, _ := u.repo.GetByID(ctx, requestID)

    if approver.Role.RoleName != "DEAN" {
        return errors.New("ท่านไม่มีสิทธิ์ในส่วนของคณบดี")
    }
    if request.Status != models.StatusPendingDean {
        return errors.New("คำร้องไม่อยู่ในขั้นตอนของคณบดี")
    }

    var nextStatus models.RequestStatus
    var newAttachment *models.Attachment

    if dto.Action == "approve" {
        if dto.File == nil {
            return errors.New("คณบดีต้องแนบเอกสารที่เซ็นแล้วเพื่ออนุมัติ")
        }

        label := "ใบสมัครที่ลงนามโดยคณบดี"
        uploadPath := fmt.Sprintf("applications/%s/%s/%s", 
            requestID.String(), label, dto.File.Filename)
            
        url, err := u.s3.UploadFile(ctx, dto.File, uploadPath)
        if err != nil {
            return fmt.Errorf("failed to upload signed document: %v", err)
        }

        newAttachment = &models.Attachment{
            AttachmentID: uuid.New(),
            RequestID:    requestID,
            FileType:     "application/pdf",
            FileURL:      url,
            Label:        label,
            CreatedAt:    time.Now(),
        }
        nextStatus = models.StatusPendingSD
    } else {
        nextStatus = models.StatusRejectedDean
    }

    // บันทึกสถานะใหม่ พร้อม Log และไฟล์แนบ (ถ้ามี)
    return u.repo.UpdateStatusWithNewAttachment(ctx, requestID, nextStatus, userID, dto.Comment, newAttachment)
}

func (u *RequestUseCase) GetRequestsForViceDean(ctx context.Context, viceDeanID uuid.UUID) ([]responses.FacultyRequestResponse, error) {
    user, err := u.userRepo.GetUserByID(ctx, viceDeanID)
    if err != nil || user.RefType != models.RefFaculty {
        return nil, errors.New("ผู้ใช้งานไม่มีสิทธิ์ในระดับคณะ")
    }
    
    facultyPrefix := user.RefID[0:3]
    requests, err := u.repo.GetByRefIDPrefix(ctx, facultyPrefix, models.StatusPendingViceDean)
    if err != nil {
        return nil, err
    }

    return utils.MapToFacultyRequestResponses(requests), nil
}

func (u *RequestUseCase) GetRequestsForDean(ctx context.Context, deanID uuid.UUID) ([]responses.FacultyRequestResponse, error) {
    user, err := u.userRepo.GetUserByID(ctx, deanID)
    if err != nil || user.RefType != models.RefFaculty {
        return nil, errors.New("ผู้ใช้งานไม่มีสิทธิ์เข้าถึงข้อมูลระดับคณะ")
    }
    
    facultyPrefix := user.RefID[0:3]
    requests, err := u.repo.GetByRefIDPrefix(ctx, facultyPrefix, models.StatusPendingDean)
    if err != nil {
        return nil, err
    }

    return utils.MapToFacultyRequestResponses(requests), nil
}

func (u *RequestUseCase) GetRequestDetails(ctx context.Context, requestID uuid.UUID, ownerID uuid.UUID) (*models.Request, error) {
    request, err := u.repo.GetRequestHistory(ctx, requestID, ownerID)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("ไม่พบคำร้องที่คุณต้องการ หรือคุณไม่มีสิทธิ์เข้าถึง")
        }
        return nil, err
    }
    return request, nil
}

func (u *RequestUseCase) GetRequestDetail(ctx context.Context, reqID uuid.UUID) (*responses.RequestDetailResponseByID, error) {
    req, err := u.repo.FindRequestByID(ctx, reqID)
    if err != nil {
        return nil, errors.New("ไม่พบคำร้องที่ระบุ")
    }

    var campusName string
    var facultyName, deptName *string

    owner := req.Owner
    if len(owner.RefID) == 5 {
        cID, _ := strconv.Atoi(string(owner.RefID[0]))
        fID, _ := strconv.Atoi(owner.RefID[1:3])
        dID, _ := strconv.Atoi(owner.RefID[3:5])

        campus, _ := u.campusRepo.FindCampusByID(ctx, cID)
        if campus != nil { campusName = campus.CampusName }

        if owner.RefType == models.RefFaculty || owner.RefType == models.RefDepartment {
            faculty, err := u.facultyRepo.FindFacultyByID(ctx, cID, fID)
            if err == nil { facultyName = &faculty.FacultyName }
        }

        if owner.RefType == models.RefDepartment {
            dept, err := u.deptRepo.FindDepartmentByID(ctx, fID, dID)
            if err == nil { deptName = &dept.DepartmentName }
        }
    }

    return utils.MapToRequestDetailResponseByID(req, campusName, facultyName, deptName), nil
}

func (u *RequestUseCase) GetAwardTemplateByRequestID(ctx context.Context, reqID uuid.UUID) (*responses.AwardTemplateResponse, error) {
	req, err := u.repo.FindRequestByID(ctx, reqID)
	if err != nil {
		return nil, errors.New("ไม่พบคำร้องที่ระบุในระบบ")
	}

	if req.Award.TemplateFileURL == "" {
		return nil, errors.New("ทุนนี้ยังไม่ได้อัปโหลดไฟล์เทมเพลต")
	}

	return &responses.AwardTemplateResponse{
		AwardID:         req.Award.AwardID.String(),
		AwardName:       req.Award.AwardName,
		TemplateFileURL: req.Award.TemplateFileURL,
	}, nil
}

func (u *RequestUseCase) GetSuccessHistory(ctx context.Context) ([]responses.PeriodHistoryResponse, error) {
	periods, err := u.periodRepo.FindHistory(ctx)
	if err != nil {
		return nil, err
	}

	var res []responses.PeriodHistoryResponse

	for _, p := range periods {
		var awardsRes []responses.AwardHistoryResponse

		for _, a := range p.Awards {
			var usersRes []responses.SuccessUserResponse

			for _, req := range a.Requests {
				owner := req.Owner
				var campusName string
				var facultyName, deptName *string

				if len(owner.RefID) == 5 {
					cID, _ := strconv.Atoi(string(owner.RefID[0]))
					fID, _ := strconv.Atoi(owner.RefID[1:3])
					dID, _ := strconv.Atoi(owner.RefID[3:5])

					campus, _ := u.campusRepo.FindCampusByID(ctx, cID)
					if campus != nil { campusName = campus.CampusName }

					f, errF := u.facultyRepo.FindFacultyByID(ctx, cID, fID)
					if errF == nil { facultyName = &f.FacultyName }

					d, errD := u.deptRepo.FindDepartmentByID(ctx, fID, dID)
					if errD == nil { deptName = &d.DepartmentName }
				}

				usersRes = append(usersRes, responses.SuccessUserResponse{
					Fname:          owner.Fname,
					Lname:          owner.Lname,
					CampusName:     campusName,
					FacultyName:    facultyName,
					DepartmentName: deptName,
				})
			}

			awardsRes = append(awardsRes, responses.AwardHistoryResponse{
				AwardID:   a.AwardID.String(),
				AwardName: a.AwardName,
				Users:     usersRes,
			})
		}

		res = append(res, responses.PeriodHistoryResponse{
			PeriodID:     p.PeriodID.String(),
			AcademicYear: p.AcademicYear,
			Semester:     p.Semester,
			Awards:       awardsRes,
		})
	}

	return res, nil
}