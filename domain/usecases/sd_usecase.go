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
)

type SDUseCase struct {
	repo             repositories.SDRepository
	s3               s3.S3Service
	announcementRepo repositories.AnnouncementRepository
	user             repositories.UserRepository
	request          repositories.RequestRepository
	periodRepo       repositories.PeriodRepository
	campus           repositories.CampusRepository
	faculty          repositories.FacultyRepository
}

func ProvideSDUseCase(repo repositories.SDRepository, s3 s3.S3Service, announcementRepo repositories.AnnouncementRepository, userRepo repositories.UserRepository, requestRepo repositories.RequestRepository, periodRepo repositories.PeriodRepository, campusRepo repositories.CampusRepository, facultyRepo repositories.FacultyRepository) *SDUseCase {
	return &SDUseCase{repo: repo, s3: s3, announcementRepo: announcementRepo, user: userRepo, request: requestRepo, periodRepo: periodRepo, campus: campusRepo, faculty: facultyRepo}
}

func (u *SDUseCase) CreatePeriod(ctx context.Context, userID uuid.UUID, req requests.CreatePeriodRequest) (*models.Period, error) {
	campusID, err := u.user.GetCampusIDByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ไม่สามารถระบุวิทยาเขตของเจ้าหน้าที่ได้: %w", err)
	}

	if req.PeriodStart.After(req.PeriodEnd) {
		return nil, errors.New("วันที่เริ่มต้นต้องไม่อยู่หลังวันที่สิ้นสุด")
	}

	isOverlapping, err := u.periodRepo.CheckOverlap(ctx, campusID, req.PeriodStart, req.PeriodEnd)
	if err != nil {
		return nil, fmt.Errorf("error checking overlap: %w", err)
	}
	if isOverlapping {
		return nil, errors.New("ช่วงเวลาการสมัครนี้ทับซ้อนกับช่วงเวลาที่มีอยู่แล้วในระบบ")
	}

	period := &models.Period{
		PeriodID:     uuid.New(),
		AcademicYear: req.AcademicYear,
		Semester:     req.Semester,
		PeriodStart:  req.PeriodStart,
		PeriodEnd:    req.PeriodEnd,
		CampusID:     campusID,
		IsActive:     req.IsActive,
	}

	if err := u.repo.SavePeriod(ctx, period); err != nil {
		return nil, err
	}

	return period, nil
}

func (u *SDUseCase) GetAllPeriods(ctx context.Context, userID uuid.UUID) ([]responses.PeriodResponse, error) {
	campusID, err := u.user.GetCampusIDByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ไม่สามารถระบุวิทยาเขตของเจ้าหน้าที่ได้: %w", err)
	}

	periods, err := u.repo.FindAllPeriods(ctx, campusID)
	if err != nil {
		return nil, err
	}

	var res []responses.PeriodResponse
	for _, p := range periods {

		awardList := []responses.AwardSummaryResponse{}
		for _, a := range p.Awards {
			awardList = append(awardList, responses.AwardSummaryResponse{
				AwardID:   a.AwardID.String(),
				AwardName: a.AwardName,
				IsActive:  a.IsActive,
				PeriodID:  p.PeriodID.String(),
			})
		}

		res = append(res, utils.MapToPeriodResponse(p))
	}

	return res, nil
}

func (u *SDUseCase) CreateAward(ctx context.Context, userID uuid.UUID, req requests.CreateAwardRequest) (*models.Award, error) {
	campusID, err := u.user.GetCampusIDByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ไม่สามารถระบุวิทยาเขตของเจ้าหน้าที่ได้: %w", err)
	}

	var templateURL string
	if req.TemplateFile != nil {
		uploadPath := fmt.Sprintf("awards/templates/%d_%s", campusID, req.TemplateFile.Filename)
		url, err := u.s3.UploadFile(ctx, req.TemplateFile, uploadPath)
		if err != nil {
			return nil, fmt.Errorf("failed to upload template: %v", err)
		}
		templateURL = url
	}

	award := &models.Award{
		AwardID:         uuid.New(),
		CampusID:        campusID,
		AwardType:       req.AwardType,
		AwardName:       req.AwardName,
		Description:     req.Description,
		TemplateFileURL: templateURL,
		RequirementJSON: req.RequirementJSON,
		PeriodID:        req.PeriodID,
		IsActive:        true,
	}

	if err := u.repo.SaveAward(ctx, award); err != nil {
		return nil, err
	}

	return award, nil
}

func (u *SDUseCase) UpdatePeriod(ctx context.Context, id uuid.UUID, req requests.UpdatePeriodRequest) error {
	existingPeriod, err := u.periodRepo.GetPeriodByID(ctx, id)
	if err != nil {
		return fmt.Errorf("ไม่พบช่วงเวลาที่ต้องการแก้ไข: %w", err)
	}

	if req.PeriodStart.After(req.PeriodEnd) {
		return errors.New("วันที่เริ่มต้นต้องไม่อยู่หลังวันที่สิ้นสุด")
	}

	isOverlapping, err := u.periodRepo.CheckOverlapExcludeID(ctx, existingPeriod.CampusID, req.PeriodStart, req.PeriodEnd, id)
	if err != nil {
		return fmt.Errorf("error checking overlap: %w", err)
	}
	if isOverlapping {
		return errors.New("ช่วงเวลาใหม่ที่ระบุทับซ้อนกับช่วงเวลาอื่นที่มีอยู่แล้ว")
	}

	period := &models.Period{
		AcademicYear: req.AcademicYear,
		Semester:     req.Semester,
		PeriodStart:  req.PeriodStart,
		PeriodEnd:    req.PeriodEnd,
		IsActive:     req.IsActive,
	}

	return u.repo.UpdatePeriod(ctx, id, period)
}

func (u *SDUseCase) DeletePeriod(ctx context.Context, id uuid.UUID) error {
	return u.repo.DeletePeriod(ctx, id)
}

func (u *SDUseCase) UpdateAward(ctx context.Context, id uuid.UUID, req requests.UpdateAwardRequest) (*models.Award, error) {
	award, err := u.repo.GetAwardByID(ctx, id)
	if err != nil {
		return nil, errors.New("ไม่พบข้อมูลรางวัลที่ต้องการอัปเดต")
	}

	if req.TemplateFile != nil {
		uploadPath := fmt.Sprintf("awards/templates/%d_%s", award.CampusID, req.TemplateFile.Filename)

		url, err := u.s3.UploadFile(ctx, req.TemplateFile, uploadPath)
		if err != nil {
			return nil, fmt.Errorf("failed to upload new template: %v", err)
		}
		award.TemplateFileURL = url
	}

	award.AwardType = req.AwardType
	award.AwardName = req.AwardName
	award.IsActive = req.IsActive
	award.Description = req.Description
	award.RequirementJSON = req.RequirementJSON

	if err := u.repo.UpdateAward(ctx, id, award); err != nil {
		return nil, err
	}

	return award, nil
}

func (u *SDUseCase) DeleteAward(ctx context.Context, id uuid.UUID) error {
	return u.repo.DeleteAward(ctx, id)
}

func (u *SDUseCase) GetPublicAnnouncements(ctx context.Context, userID uuid.UUID) ([]responses.AnnouncementResponse, error) {
	campusID, err := u.user.GetCampusIDByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("ไม่สามารถระบุวิทยาเขตของผู้ใช้งานได้")
	}

	announcements, err := u.announcementRepo.FindPublicAnnouncements(ctx, campusID)
	if err != nil {
		return nil, err
	}

	return utils.MapToAnnouncementResponses(announcements), nil
}

func (u *SDUseCase) CreateAnnouncement(ctx context.Context, req requests.CreateAnnouncementRequest) error {
	announcement := &models.Announcement{
		AnnouncementID: uuid.New(),
		Title:          req.Title,
		Description:    req.Description,
		IsActive:       true,
		CampusID:       req.CampusID,
		CreatedAt:      time.Now(),
	}
	return u.announcementRepo.Create(ctx, announcement)
}

func (u *SDUseCase) UpdateAnnouncement(ctx context.Context, id uuid.UUID, req requests.UpdateAnnouncementRequest) error {
	a, err := u.announcementRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	a.Title = req.Title
	a.Description = req.Description
	a.IsActive = req.IsActive

	return u.announcementRepo.Update(ctx, a)
}

func (u *SDUseCase) DeleteAnnouncement(ctx context.Context, id uuid.UUID) error {
	return u.announcementRepo.Delete(ctx, id)
}

func (u *SDUseCase) GetPendingSDApplications(ctx context.Context, userID uuid.UUID) ([]responses.ApplicationResponse, error) {
	campusID, err := u.user.GetCampusIDByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("ไม่สามารถระบุวิทยาเขตของเจ้าหน้าที่ได้")
	}

	requests, err := u.request.FindByStatusAndCampus(ctx, models.StatusPendingSD, campusID)
	if err != nil {
		return nil, err
	}

	return utils.MapToApplicationResponses(requests), nil
}

func (u *SDUseCase) ReviewApplication(ctx context.Context, userID uuid.UUID, requestID uuid.UUID, req requests.ReviewRequest) error {
	application, err := u.request.GetByID(ctx, requestID)
	if err != nil {
		return errors.New("ไม่พบข้อมูลใบสมัคร")
	}

	sdCampusID, _ := u.user.GetCampusIDByUserID(ctx, userID)
	if application.CampusID != sdCampusID {
		return errors.New("คุณไม่มีสิทธิ์จัดการใบสมัครข้ามวิทยาเขต")
	}

	var nextStatus models.RequestStatus
	switch req.Action {
	case "approve":
		nextStatus = models.StatusPendingCommittee
	case "need_docs":
		nextStatus = models.StatusNeedsDocs
	default:
		return errors.New("action ไม่ถูกต้อง")
	}

	return u.request.UpdateStatusWithLog(ctx, requestID, nextStatus, userID, req.Comment)
}

func (u *SDUseCase) UpdateAwardType(ctx context.Context, userID uuid.UUID, requestID uuid.UUID, req requests.UpdateAwardTypeRequest) error {
	application, err := u.request.GetByID(ctx, requestID)
	if err != nil {
		return errors.New("ไม่พบข้อมูลใบสมัคร")
	}

	sdCampusID, _ := u.user.GetCampusIDByUserID(ctx, userID)
	if application.CampusID != sdCampusID {
		return errors.New("คุณไม่มีสิทธิ์จัดการใบสมัครข้ามวิทยาเขต")
	}

	newAwardID, err := uuid.Parse(req.NewAwardID)
	if err != nil {
		return errors.New("ID รางวัลใหม่ไม่ถูกต้อง")
	}

	newAward, err := u.repo.GetAwardByID(ctx, newAwardID)
	if err != nil || newAward.CampusID != sdCampusID {
		return errors.New("ไม่พบข้อมูลรางวัลที่เลือก หรือรางวัลไม่อยู่ในวิทยาเขตของคุณ")
	}

	comment := fmt.Sprintf("เปลี่ยนประเภทรางวัลจาก %s เป็น %s", application.Award.AwardName, newAward.AwardName)
	return u.request.UpdateAwardWithLog(ctx, requestID, newAwardID, userID, comment)
}

func (u *SDUseCase) GetAvailableAwards(ctx context.Context, userID uuid.UUID) ([]responses.AwardDropdownResponse, error) {
	campusID, err := u.user.GetCampusIDByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("ไม่สามารถระบุวิทยาเขตของเจ้าหน้าที่ได้")
	}

	awards, err := u.repo.FindAwardsByCampus(ctx, campusID)
	if err != nil {
		return nil, err
	}

	res := make([]responses.AwardDropdownResponse, 0)
	for _, a := range awards {
		res = append(res, responses.AwardDropdownResponse{
			AwardID:   a.AwardID.String(),
			AwardName: a.AwardName,
		})
	}
	return res, nil
}

func (u *SDUseCase) GetCampusAwardsByPeriod(ctx context.Context, userID uuid.UUID) ([]responses.PeriodWithAwardsResponse, error) {
	campusID, err := u.user.GetCampusIDByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("ไม่สามารถระบุวิทยาเขตของเจ้าหน้าที่ได้")
	}

	periods, err := u.repo.FindPeriodsWithAwardsByCampus(ctx, campusID)
	if err != nil {
		return nil, err
	}

	var result []responses.PeriodWithAwardsResponse
	for _, p := range periods {
		var awards []responses.AwardSummaryResponse
		for _, a := range p.Awards {
			awards = append(awards, responses.AwardSummaryResponse{
				AwardID:         a.AwardID.String(),
				AwardName:       a.AwardName,
				AwardType:       a.AwardType,
				Description:     a.Description,
				RequirementJSON: a.RequirementJSON,
				TemplateFileURL: a.TemplateFileURL,
				IsActive:        a.IsActive,
				PeriodID:        p.PeriodID.String(),
			})
		}

		result = append(result, responses.PeriodWithAwardsResponse{
			PeriodID:     p.PeriodID.String(),
			AcademicYear: p.AcademicYear,
			Semester:     p.Semester,
			Awards:       awards,
		})
	}

	return result, nil
}

func (u *SDUseCase) GetAwardDetail(ctx context.Context, userID uuid.UUID, awardID uuid.UUID) (*responses.AwardResponse, error) {
	campusID, err := u.user.GetCampusIDByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("ไม่สามารถระบุวิทยาเขตของเจ้าหน้าที่ได้")
	}

	award, err := u.repo.GetAwardById(ctx, awardID)
	if err != nil {
		return nil, errors.New("ไม่พบข้อมูลรางวัลที่ระบุ")
	}

	if award.CampusID != campusID && award.CampusID != 0 {
		return nil, errors.New("คุณไม่มีสิทธิ์เข้าถึงข้อมูลรางวัลของวิทยาเขตอื่น")
	}

	return &responses.AwardResponse{
		AwardID:         award.AwardID.String(),
		AwardName:       award.AwardName,
		AwardType:       award.AwardType,
		Description:     award.Description,
		RequirementJSON: award.RequirementJSON,
		IsActive:        award.IsActive,
		AcademicYear:    award.Period.AcademicYear,
		Semester:        award.Period.Semester,
		TemplateFileURL: award.TemplateFileURL,
	}, nil
}

func (u *SDUseCase) GetPeriodDetail(ctx context.Context, userID uuid.UUID, periodID uuid.UUID) (responses.PeriodDetailResponse, error) {
	period, err := u.repo.FindPeriodByID(ctx, periodID)
	if err != nil {
		return responses.PeriodDetailResponse{}, err
	}

	return utils.MapToPeriodDetailResponse(period), nil
}

func (u *SDUseCase) GetAnnouncementDetail(ctx context.Context, id uuid.UUID) (*responses.AnnouncementResponse, error) {
	announcement, err := u.announcementRepo.GetAnnouncementByID(ctx, id)
	if err != nil {
		return nil, errors.New("ไม่พบข้อมูลประกาศ หรือประกาศยังไม่ถูกเผยแพร่")
	}

	return utils.MapToAnnouncementResponse(announcement), nil
}

func (u *SDUseCase) GetRequestsForSD(ctx context.Context, sdID uuid.UUID) ([]responses.AllRequestResponse, error) {
    user, err := u.user.GetUserByID(ctx, sdID)
    if err != nil || user.Role.RoleName != "SD_STAFF" {
        return nil, errors.New("ไม่มีสิทธิ์เข้าถึงข้อมูลระดับ SD")
    }

    campusID, _ := strconv.Atoi(string(user.RefID[0]))

    requests, err := u.request.GetRequestsByCampus(ctx, campusID)
    if err != nil {
        return nil, err
    }

    sdCampus, _ := u.campus.FindCampusByID(ctx, campusID)
    sdCampusName := ""
    if sdCampus != nil {
        sdCampusName = sdCampus.CampusName
    }

    var res []responses.AllRequestResponse
    for _, req := range requests {
        owner := req.Owner
        facultyName := ""

        if len(owner.RefID) == 5 {
            fID, _ := strconv.Atoi(owner.RefID[1:3])
            
            faculty, errF := u.faculty.FindFacultyByID(ctx, campusID, fID)
            if errF == nil {
                facultyName = faculty.FacultyName
            }
        }

        res = append(res, responses.AllRequestResponse{
            RequestID:   req.RequestID.String(),
            StudentName: owner.Fname + " " + owner.Lname,
            AwardName:   req.Award.AwardName,
            Status:      string(req.Status),
            CampusName:  sdCampusName,
            FacultyName: facultyName,
            CreatedAt:   req.CreatedAt.Format("02 Jan 2006"),
        })
    }

    return res, nil
}