package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/db"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func main() {
	resetOnly := flag.Bool("reset-only", false, "Clear all data without seeding")
	flag.Parse()

	cfg := configs.ProvideConfig()
	gormDB := db.ProvideGormDB(cfg)

	log.Println("🧹 Clearing database...")
	clearDatabase(gormDB)

	if *resetOnly {
		log.Println("✅ Database cleared. Exiting...")
		return
	}

	log.Println("🌱 Starting Massive Seeding for KU...")
	runMassiveSeed(gormDB)
	log.Println("🚀 Massive Seeding Completed!")
}

func clearDatabase(db *gorm.DB) {
	tables := []string{
		"\"ApproveLog\"", "\"Attachment\"", "\"Request\"", "\"Award\"",
		"\"User\"", "\"Role\"", "\"Department\"", "\"Faculty\"",
		"\"Period\"", "\"Campus\"", "\"Announcement\"",
	}
	for _, table := range tables {
		db.Exec(fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table))
	}
}

func runMassiveSeed(db *gorm.DB) {
	rand.Seed(time.Now().UnixNano())

	// 1. CAMPUSES
	campuses := []models.Campus{
		{CampusID: 1, CampusName: "บางเขน", IsActive: true},
		{CampusID: 2, CampusName: "กำแพงแสน", IsActive: true},
		{CampusID: 3, CampusName: "ศรีราชา", IsActive: true},
	}
	db.Create(&campuses)

	// 2. FACULTIES (Bangkhen Only for demo)
	faculties := []models.Faculty{
		{CampusID: 1, FacultyID: 10, FacultyName: "คณะวิศวกรรมศาสตร์", IsActive: true},
		{CampusID: 1, FacultyID: 20, FacultyName: "คณะวิทยาศาสตร์", IsActive: true},
		{CampusID: 1, FacultyID: 30, FacultyName: "คณะเกษตร", IsActive: true},
		{CampusID: 1, FacultyID: 40, FacultyName: "คณะมนุษยศาสตร์", IsActive: true},
	}
	db.Create(&faculties)

	// 3. DEPARTMENTS (Engineering Bangkhen)
	deptNames := []string{"วิศวกรรมคอมพิวเตอร์", "วิศวกรรมไฟฟ้า", "วิศวกรรมเครื่องกล", "วิศวกรรมโยธา", "วิศวกรรมอุตสาหการ"}
	var deptRefIDs []string
	for i, name := range deptNames {
		deptID := i + 1
		refID := fmt.Sprintf("%d%02d%02d", 1, 10, deptID)

		db.Create(&models.Department{
			FacultyID:      10,
			DepartmentID:   deptID,
			DepartmentName: name,
			RefID:          refID,
			IsActive:       true,
		})
		deptRefIDs = append(deptRefIDs, refID)
	}

	// 4. PERIODS
	periodID := uuid.New()
	db.Create(&models.Period{
		PeriodID:     periodID,
		AcademicYear: 2026,
		Semester:     2,
		PeriodStart:  time.Now().AddDate(0, -1, 0),
		PeriodEnd:    time.Now().AddDate(0, 1, 0),
		CampusID:     1,
	})

	// 5. ROLES (Updated RefID to match 5-digit system)
	roleMap := make(map[string]uuid.UUID)

	roleDefinitions := []struct {
		Name    string
		RefType models.RefType
		RefID   string
	}{
		// ระดับวิทยาเขต (Level 1: C0000)
		{"ADMIN", models.RefCampus, "10000"},
		{"PRESIDENT", models.RefCampus, "10000"},
		{"COMMITTEE", models.RefCampus, "10000"},
		{"COMMITTEE_HEAD", models.RefCampus, "10000"},
		{"SD_STAFF", models.RefCampus, "10000"},

		// ระดับคณะ (Level 2: CFF00) - ตัวอย่างคณะวิศวะ (10)
		{"DEAN", models.RefFaculty, "11000"},
		{"VICE_DEAN", models.RefFaculty, "11000"},

		// ระดับภาควิชา (Level 3: CFFDD) - ตัวอย่างภาคคอม (01)
		{"DEPARTMENT_HEAD", models.RefDepartment, "11001"},
		{"STUDENT", models.RefDepartment, "11001"},
	}

	for _, r := range roleDefinitions {
		id := uuid.New()
		db.Create(&models.Role{
			RoleID:   id,
			RoleName: r.Name,
			RefType:  r.RefType,
			RefID:    r.RefID,
		})
		roleMap[r.Name] = id
	}

	// 6. AWARDS
	awardTypes := []string{"ทุนเรียนดี", "ทุนกิจกรรมเด่น", "ทุนวิจัยนิสิต", "ทุนช่วยเหลือฉุกเฉิน"}
	var awardIDs []uuid.UUID
	for _, name := range awardTypes {
		id := uuid.New()
		db.Create(&models.Award{
			AwardID:         id,
			CampusID:        1,
			AwardType:       "ทุนรัฐบาล/มหาลัย",
			AwardName:       name + " ประจำปี 2569",
			IsActive:        true,
			Description:     "รายละเอียดทุน " + name,
			PeriodID:        periodID,
			TemplateFileURL: "https://meepos.s3.ap-southeast-1.amazonaws.com/awards/templates/General-Request.pdf",
			RequirementJSON: `[{"label":"ภาพถ่าย","type":"image","required":true,"extensions":["png"]},{"label":"SIGNED_BY_STUDENT","type":"file","required":true,"extensions":["pdf"]}]`,
		})
		awardIDs = append(awardIDs, id)
	}

	// 7. TEST USERS - ครบทุก Role เชื่อมกันทั้ง Flow
	// Flow: STUDENT → DEPARTMENT_HEAD → VICE_DEAN → DEAN → SD_STAFF → COMMITTEE → PRESIDENT → COMPLETED
	// ทั้งหมดอยู่ใต้: Campus 1 (บางเขน) → Faculty 10 (วิศวกรรมศาสตร์) → Dept 01 (วิศวกรรมคอมพิวเตอร์)

	// กำหนด UUID ล่วงหน้าเพื่อใช้ในการอ้างอิง ApproveLog
	studentUID := uuid.New()
	headUID := uuid.New()
	sdUID := uuid.New()
	viceDeanUID := uuid.New()
	deanUID := uuid.New()
	committeeHeadUID := uuid.New()
	presidentUID := uuid.New()

	// 7.1 STUDENT (ภาควิศวกรรมคอมพิวเตอร์ - RefID: 11001)
	db.Create(&models.User{
		UserID:      studentUID,
		Username:    "b6410500000",
		Email:       "pachara.pro@ku.th",
		Prefix:      "นาย",
		Fname:       "พัชระ",
		Lname:       "โปรดปราน",
		RefType:     models.RefDepartment,
		RefID:       "11001",
		RoleID:      roleMap["STUDENT"],
		DateOfBirth: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
	})

	// 7.2 DEPARTMENT_HEAD (ภาควิศวกรรมคอมพิวเตอร์ - RefID: 11001)
	db.Create(&models.User{
		UserID:   headUID,
		Username: "head_cpe",
		Email:    "peekapoh9@gmail.com",
		Prefix:   "ผศ.ดร.",
		Fname:    "สมศักดิ์",
		Lname:    "เจริญสุข",
		RefType:  models.RefDepartment,
		RefID:    "11001",
		RoleID:   roleMap["DEPARTMENT_HEAD"],
	})

	// 7.3 SD_STAFF (วิทยาเขตบางเขน - RefID: 10000)
	db.Create(&models.User{
		UserID:   sdUID,
		Username: "sd_staff",
		Email:    "pacharaprompang1@gmail.com",
		Prefix:   "นาย",
		Fname:    "พัชระ",
		Lname:    "พรหมแพง",
		RefType:  models.RefCampus,
		RefID:    "10000",
		RoleID:   roleMap["SD_STAFF"],
	})

	// 7.4 VICE_DEAN (คณะวิศวกรรมศาสตร์ - RefID: 11000)
	db.Create(&models.User{
		UserID:   viceDeanUID,
		Username: "vdean_eng",
		Email:    "anusit.s@hwp.ac.th",
		Prefix:   "รศ.ดร.",
		Fname:    "อนุสิทธิ์",
		Lname:    "ศรีคีรินทร์",
		RefType:  models.RefFaculty,
		RefID:    "11000",
		RoleID:   roleMap["VICE_DEAN"],
	})

	// 7.5 DEAN (คณะวิศวกรรมศาสตร์ - RefID: 11000)
	db.Create(&models.User{
		UserID:   deanUID,
		Username: "dean_eng",
		Email:    "anusit.srikhirin@gmail.com",
		Prefix:   "ศ.ดร.",
		Fname:    "อนุสิทธิ์",
		Lname:    "ศรีคิรินทร์",
		RefType:  models.RefFaculty,
		RefID:    "11000",
		RoleID:   roleMap["DEAN"],
	})

	// 7.6 COMMITTEE_HEAD (วิทยาเขตบางเขน - RefID: 10000)
	db.Create(&models.User{
		UserID:   committeeHeadUID,
		Username: "committee_head",
		Email:    "ku.t3ch@gmail.com",
		Prefix:   "รศ.ดร.",
		Fname:    "กฤตภาส",
		Lname:    "วงศ์สวัสดิ์",
		RefType:  models.RefCampus,
		RefID:    "10000",
		RoleID:   roleMap["COMMITTEE_HEAD"],
	})

	// 7.7 PRESIDENT (วิทยาเขตบางเขน - RefID: 10000)
	db.Create(&models.User{
		UserID:   presidentUID,
		Username: "president",
		Email:    "lukiasa369@gmail.com",
		Prefix:   "ศ.ดร.",
		Fname:    "วิชัย",
		Lname:    "ธนาสิริ",
		RefType:  models.RefCampus,
		RefID:    "10000",
		RoleID:   roleMap["PRESIDENT"],
	})

	// 8. STAFF USERS (Heads per Dept - ภาคอื่นๆ)
	deptHeadFirstNames := []string{"วิชัย", "อนุชา", "กฤษณา", "ธีรพงษ์", "มานิตย์"}
	deptHeadLastNames := []string{"ศรีสมบัติ", "เจริญพร", "ภูวนาถ", "สิทธิชัย", "ธนะสาร"}
	for i, refID := range deptRefIDs {
		if refID == "11001" {
			continue
		}
		db.Create(&models.User{
			UserID:   uuid.New(),
			Username: fmt.Sprintf("head_%s", refID),
			Email:    fmt.Sprintf("head%s@ku.th", refID),
			Prefix:   "ผศ.ดร.",
			Fname:    deptHeadFirstNames[i],
			Lname:    deptHeadLastNames[i],
			RefType:  models.RefDepartment,
			RefID:    refID,
			RoleID:   roleMap["DEPARTMENT_HEAD"],
		})
	}

	// ========================================================================
	// 9. นิสิตเพิ่มเติมในภาคคอม (11001) เพื่อให้ Department Head มี Request ให้ดู
	// ========================================================================
	firstNames := []string{"ณัฐพล", "กมลชนก", "ธนกฤต", "พิมพ์ลภัส", "ภูมิพัฒน์", "ชลธิชา", "ศุภกร", "ปาริฉัตร", "กิตติพงศ์", "อรวรรณ"}
	lastNames := []string{"สุขสมบูรณ์", "เตชะวัฒนา", "ศรีสุวรรณ", "พงศ์ภัทรา", "วัฒนสิน", "อมรเทพ", "จิรภัทร์", "ธนาศิลป์"}

	var extraStudentIDs []uuid.UUID
	for i := 1; i <= 15; i++ {
		sid := uuid.New()
		extraStudentIDs = append(extraStudentIDs, sid)
		prefix := "นาย"
		if i%3 == 0 {
			prefix = "นางสาว" 
		}
		db.Create(&models.User{
			UserID:      sid,
			Username:    fmt.Sprintf("b%d", 66100000+i),
			Email:       fmt.Sprintf("std.cpe%d@ku.th", i),
			Prefix:      prefix,
			Fname:       firstNames[rand.Intn(len(firstNames))],
			Lname:       lastNames[rand.Intn(len(lastNames))],
			RefType:     models.RefDepartment,
			RefID:       "11001",
			RoleID:      roleMap["STUDENT"],
			DateOfBirth: time.Date(2003, time.Month(rand.Intn(12)+1), rand.Intn(28)+1, 0, 0, 0, 0, time.UTC),
		})
	}

	// นิสิตภาคอื่นๆ (ไฟฟ้า, เครื่องกล ฯลฯ)
	for i := 1; i <= 10; i++ {
		sid := uuid.New()
		refID := deptRefIDs[1+rand.Intn(len(deptRefIDs)-1)] // เลือกภาคอื่นที่ไม่ใช่คอม
		db.Create(&models.User{
			UserID:      sid,
			Username:    fmt.Sprintf("b%d", 66200000+i),
			Email:       fmt.Sprintf("std.other%d@ku.th", i),
			Prefix:      "นาย",
			Fname:       firstNames[rand.Intn(len(firstNames))],
			Lname:       lastNames[rand.Intn(len(lastNames))],
			RefType:     models.RefDepartment,
			RefID:       refID,
			RoleID:      roleMap["STUDENT"],
			DateOfBirth: time.Date(2003, time.Month(rand.Intn(12)+1), rand.Intn(28)+1, 0, 0, 0, 0, time.UTC),
		})
	}

	// ========================================================================
	// 10. สร้าง REQUESTS ที่สมจริง - มีคำขอค้างอยู่ทุก Stage ของ Flow
	// ========================================================================
	log.Println("📋 Creating realistic requests at every approval stage...")

	now := time.Now()
	sampleFileURL := "https://meepos.s3.ap-southeast-1.amazonaws.com/samples/General-Request.pdf"

	// Helper: สร้าง Request + Attachment + ApproveLog ตาม stage
	createRequest := func(owner uuid.UUID, awardID uuid.UUID, status models.RequestStatus, daysAgo int, logs []models.ApproveLog) uuid.UUID {
		rid := uuid.New()
		createdAt := now.AddDate(0, 0, -daysAgo)
		db.Create(&models.Request{
			RequestID: rid, CampusID: 1, RequestOwner: owner,
			AwardID: awardID, Status: status, CreatedAt: createdAt,
		})
		db.Create(&models.Attachment{
			RequestID: rid, AttachmentID: uuid.New(),
			FileType: "application/pdf", FileURL: sampleFileURL,
			Label: "ภาพถ่าย", CreatedAt: createdAt,
		})
		db.Create(&models.Attachment{
			RequestID: rid, AttachmentID: uuid.New(),
			FileType: "application/pdf", FileURL: sampleFileURL,
			Label: "SIGNED_BY_STUDENT", CreatedAt: createdAt,
		})
		for _, l := range logs {
			l.RequestID = rid
			db.Create(&l)
		}
		return rid
	}

	// --- A) Requests ของ test user (pachara.pro@ku.th) - มีหลาย status ---
	log.Println("  → คำขอของ pachara.pro@ku.th (STUDENT)")

	// A1: คำขอที่ COMPLETED (ผ่านครบทุกขั้นตอน)
	createRequest(studentUID, awardIDs[0], models.StatusCompleted, 45, []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "เอกสารครบ อนุมัติ", Time: now.AddDate(0, 0, -43)},
		{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "ตรวจสอบแล้ว ส่งต่อคณบดี", Time: now.AddDate(0, 0, -40)},
		{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -37)},
		{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusPendingCommittee, Comment: "เอกสารครบถ้วน ส่งคณะกรรมการ", Time: now.AddDate(0, 0, -34)},
		{ApproveID: uuid.New(), ApproverID: committeeHeadUID, Status: models.StatusPendingPresident, Comment: "คณะกรรมการมีมติอนุมัติ", Time: now.AddDate(0, 0, -30)},
		{ApproveID: uuid.New(), ApproverID: presidentUID, Status: models.StatusCompleted, Comment: "อนุมัติโดยอธิการบดี", Time: now.AddDate(0, 0, -25)},
	})

	// A2: คำขอที่ค้างอยู่ที่ PENDING_HEAD (รอหัวหน้าภาค)
	createRequest(studentUID, awardIDs[1], models.StatusPendingHead, 3, nil)

	// A3: คำขอที่ค้างอยู่ที่ PENDING_VICEDEAN (ผ่าน Head แล้ว)
	createRequest(studentUID, awardIDs[2], models.StatusPendingViceDean, 10, []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "เอกสารถูกต้อง ส่งต่อ", Time: now.AddDate(0, 0, -8)},
	})

	// A4: คำขอที่ NEEDS_DOCS (SD ขอเอกสารเพิ่ม)
	createRequest(studentUID, awardIDs[0], models.StatusNeedsDocs, 20, []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -18)},
		{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -16)},
		{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -14)},
		{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusNeedsDocs, Comment: "กรุณาแนบสำเนาบัตรประชาชนเพิ่มเติม", Time: now.AddDate(0, 0, -12)},
	})

	// A5: คำขอที่ REJECTED_BY_HEAD
	createRequest(studentUID, awardIDs[3], models.StatusRejectedHead, 30, []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusRejectedHead, Comment: "เอกสารไม่ครบตามเกณฑ์ กรุณายื่นใหม่", Time: now.AddDate(0, 0, -28)},
	})

	// --- B) Requests ค้างที่ PENDING_HEAD (Department Head จะเห็น) ---
	log.Println("  → คำขอรอหัวหน้าภาค (PENDING_HEAD)")
	for i := 0; i < 4; i++ {
		createRequest(extraStudentIDs[i], awardIDs[rand.Intn(len(awardIDs))], models.StatusPendingHead, rand.Intn(7)+1, nil)
	}

	// --- C) Requests ค้างที่ PENDING_VICEDEAN (Vice Dean จะเห็น) ---
	log.Println("  → คำขอรอรองคณบดี (PENDING_VICEDEAN)")
	for i := 4; i < 7; i++ {
		daysAgo := rand.Intn(10) + 5
		createRequest(extraStudentIDs[i], awardIDs[rand.Intn(len(awardIDs))], models.StatusPendingViceDean, daysAgo, []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "ตรวจสอบเอกสารแล้ว ส่งต่อรองคณบดี", Time: now.AddDate(0, 0, -(daysAgo - 2))},
		})
	}

	// --- D) Requests ค้างที่ PENDING_DEAN (Dean จะเห็น) ---
	log.Println("  → คำขอรอคณบดี (PENDING_DEAN)")
	for i := 7; i < 10; i++ {
		daysAgo := rand.Intn(10) + 8
		createRequest(extraStudentIDs[i], awardIDs[rand.Intn(len(awardIDs))], models.StatusPendingDean, daysAgo, []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 2))},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "ตรวจสอบแล้ว อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 4))},
		})
	}

	// --- E) Requests ค้างที่ PENDING_SD (SD จะเห็น) ---
	log.Println("  → คำขอรอ SD ตรวจสอบ (PENDING_SD)")
	for i := 10; i < 13; i++ {
		daysAgo := rand.Intn(10) + 10
		createRequest(extraStudentIDs[i], awardIDs[rand.Intn(len(awardIDs))], models.StatusPendingSD, daysAgo, []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 2))},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 4))},
			{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "ลงนามแล้ว ส่ง SD", Time: now.AddDate(0, 0, -(daysAgo - 6))},
		})
	}

	// --- F) Requests ค้างที่ PENDING_COMMITTEE (Committee Head จะเห็น) ---
	log.Println("  → คำขอรอคณะกรรมการ (PENDING_COMMITTEE)")
	for i := 13; i < 15; i++ {
		daysAgo := rand.Intn(10) + 14
		createRequest(extraStudentIDs[i], awardIDs[rand.Intn(len(awardIDs))], models.StatusPendingCommittee, daysAgo, []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 2))},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 4))},
			{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "ลงนาม ส่ง SD", Time: now.AddDate(0, 0, -(daysAgo - 6))},
			{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusPendingCommittee, Comment: "เอกสารถูกต้อง ส่งคณะกรรมการ", Time: now.AddDate(0, 0, -(daysAgo - 8))},
		})
	}

	// --- G) Requests ค้างที่ PENDING_PRESIDENT (President จะเห็น) ---
	log.Println("  → คำขอรออธิการบดี (PENDING_PRESIDENT)")
	for i := 0; i < 3; i++ {
		daysAgo := rand.Intn(5) + 18
		createRequest(extraStudentIDs[i], awardIDs[rand.Intn(len(awardIDs))], models.StatusPendingPresident, daysAgo, []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 2))},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 4))},
			{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "ลงนามแล้ว", Time: now.AddDate(0, 0, -(daysAgo - 6))},
			{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusPendingCommittee, Comment: "ส่งคณะกรรมการ", Time: now.AddDate(0, 0, -(daysAgo - 8))},
			{ApproveID: uuid.New(), ApproverID: committeeHeadUID, Status: models.StatusPendingPresident, Comment: "คณะกรรมการมีมติอนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 10))},
		})
	}

	// --- H) Requests ที่ COMPLETED (ประวัติเก่า) ---
	log.Println("  → คำขอที่ดำเนินการเสร็จสิ้น (COMPLETED)")
	for i := 3; i < 8; i++ {
		daysAgo := rand.Intn(30) + 40
		createRequest(extraStudentIDs[i], awardIDs[rand.Intn(len(awardIDs))], models.StatusCompleted, daysAgo, []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 3))},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 6))},
			{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "ลงนามอนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 9))},
			{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusPendingCommittee, Comment: "ส่งคณะกรรมการ", Time: now.AddDate(0, 0, -(daysAgo - 12))},
			{ApproveID: uuid.New(), ApproverID: committeeHeadUID, Status: models.StatusPendingPresident, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -(daysAgo - 15))},
			{ApproveID: uuid.New(), ApproverID: presidentUID, Status: models.StatusCompleted, Comment: "อนุมัติทุน", Time: now.AddDate(0, 0, -(daysAgo - 20))},
		})
	}

	// --- I) Requests ที่ถูก REJECTED (ประวัติ) ---
	log.Println("  → คำขอที่ถูกปฏิเสธ (REJECTED)")
	createRequest(extraStudentIDs[8], awardIDs[1], models.StatusRejectedViceDean, 25, []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -23)},
		{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusRejectedViceDean, Comment: "ไม่ตรงเกณฑ์ของคณะ", Time: now.AddDate(0, 0, -21)},
	})
	createRequest(extraStudentIDs[9], awardIDs[2], models.StatusRejectedDean, 35, []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -33)},
		{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -31)},
		{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusRejectedDean, Comment: "งบประมาณทุนหมดแล้ว", Time: now.AddDate(0, 0, -29)},
	})

	// --- J) Requests ที่ NEEDS_DOCS (SD ขอเอกสารเพิ่ม) ---
	log.Println("  → คำขอที่รอเอกสารเพิ่มเติม (NEEDS_DOCS)")
	createRequest(extraStudentIDs[10], awardIDs[0], models.StatusNeedsDocs, 8, []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -7)},
		{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: now.AddDate(0, 0, -6)},
		{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "ลงนาม", Time: now.AddDate(0, 0, -5)},
		{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusNeedsDocs, Comment: "ขอใบรับรองผลการเรียนฉบับล่าสุด", Time: now.AddDate(0, 0, -3)},
	})

	log.Printf("✅ Seeded realistic data: 7 test users + 25 extra students + ~35 requests across all stages")
}
