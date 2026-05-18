package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/nannapat16407/nisit-deeden-backend/configs"
	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
	"github.com/nannapat16407/nisit-deeden-backend/internal/infrastructure/db"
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

	// 3. DEPARTMENTS (Science Faculty, Bangkhen)
	deptNames := []string{"วิทยาการคอมพิวเตอร์", "เคมี", "คณิตศาสตร์", "ฟิสิกส์", "จุลชีววิทยา"}
	var deptRefIDs []string
	scienceFacultyID := 20
	for i, name := range deptNames {
		deptID := i + 1
		refID := fmt.Sprintf("%d%02d%02d", 1, scienceFacultyID, deptID)

		db.Create(&models.Department{
			FacultyID:      scienceFacultyID,
			DepartmentID:   deptID,
			DepartmentName: name,
			RefID:          refID,
			IsActive:       true,
		})
		deptRefIDs = append(deptRefIDs, refID)
	}

	// 4. PERIODS (4 ช่วงเวลา: อดีต 2, ปัจจุบัน 1, อนาคต 1)
	now := time.Now()
	pastCommitteeFileURL := "http://localhost:9000/nisit-deeden-dev/periods/committee/committee-approval.pdf"
	pastPresidentFileURL := "http://localhost:9000/nisit-deeden-dev/periods/president/president-approval.pdf"

	pastPeriod1ID := uuid.New()
	pastPeriod2ID := uuid.New()
	currentPeriodID := uuid.New()
	futurePeriodID := uuid.New()

	db.Create(&models.Period{
		PeriodID:         pastPeriod1ID,
		AcademicYear:     2566,
		Semester:         2,
		PeriodStart:      time.Date(2022, 9, 13, 12, 37, 47, 0, time.UTC),
		PeriodEnd:        time.Date(2022, 11, 13, 12, 37, 47, 0, time.UTC),
		CampusID:         1,
		CommitteeFileURL: pastCommitteeFileURL,
		PresidentFileURL: pastPresidentFileURL,
		IsActive:         false,
	})

	db.Create(&models.Period{
		PeriodID:         pastPeriod2ID,
		AcademicYear:     2567,
		Semester:         2,
		PeriodStart:      time.Date(2023, 9, 13, 12, 37, 47, 0, time.UTC),
		PeriodEnd:        time.Date(2023, 11, 13, 12, 37, 47, 0, time.UTC),
		CampusID:         1,
		CommitteeFileURL: pastCommitteeFileURL,
		PresidentFileURL: pastPresidentFileURL,
		IsActive:         false,
	})

	currentCommitteeFileURL := "http://localhost:9000/nisit-deeden-dev/periods/committee/committee-current-approval.pdf"

	db.Create(&models.Period{
		PeriodID:         currentPeriodID,
		AcademicYear:     2568,
		Semester:         2,
		PeriodStart:      time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:        time.Date(2026, 8, 31, 23, 59, 59, 0, time.UTC),
		CampusID:         1,
		CommitteeFileURL: currentCommitteeFileURL,
		PresidentFileURL: "",
		IsActive:         true,
	})

	db.Create(&models.Period{
		PeriodID:         futurePeriodID,
		AcademicYear:     2569,
		Semester:         1,
		PeriodStart:      time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:        time.Date(2026, 11, 30, 23, 59, 59, 0, time.UTC),
		CampusID:         1,
		CommitteeFileURL: "",
		PresidentFileURL: "",
		IsActive:         false,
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

		// ระดับคณะ (Level 2: CFF00) - คณะวิทยาศาสตร์ (20)
		{"DEAN", models.RefFaculty, "12000"},
		{"VICE_DEAN", models.RefFaculty, "12000"},

		// ระดับภาควิชา (Level 3: CFFDD) - ภาควิทยาการคอมพิวเตอร์ (01)
		{"DEPARTMENT_HEAD", models.RefDepartment, "12001"},
		{"STUDENT", models.RefDepartment, "12001"},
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
	requirementJSON := `[{"label":"ภาพถ่าย","type":"image","required":true,"extensions":["png"]},{"label":"SIGNED_BY_STUDENT","type":"file","required":true,"extensions":["pdf"]}]`

	buildAwardDescription := func(name string) string {
		switch {
		case strings.Contains(name, "ความประพฤติดี"):
			return "เกณฑ์การรับสมัคร: มีความประพฤติดี ไม่มีประวัติการกระทำผิดวินัย และได้รับการรับรองจากอาจารย์ที่ปรึกษาหรือหัวหน้าภาควิชา"
		case strings.Contains(name, "นวัตกรรม"):
			return "เกณฑ์การรับสมัคร: มีผลงานหรือโครงการด้านนวัตกรรมที่นำไปใช้ได้จริง พร้อมเอกสารอธิบายแนวคิด ผลกระทบ และหลักฐานผลงาน"
		case strings.Contains(name, "วิจัย"):
			return "เกณฑ์การรับสมัคร: มีผลงานวิจัยหรือโครงงานวิจัยที่ชัดเจน พร้อมบทคัดย่อและหลักฐานการนำเสนอหรือตีพิมพ์ (ถ้ามี)"
		case strings.Contains(name, "กิจกรรม"):
			return "เกณฑ์การรับสมัคร: มีส่วนร่วมกิจกรรมนิสิตอย่างต่อเนื่อง และมีผลงานเชิงประจักษ์ด้านความเป็นผู้นำหรือการทำประโยชน์ต่อส่วนร่วม"
		case strings.Contains(name, "ผลการเรียน") || strings.Contains(name, "วิชาการ"):
			return "เกณฑ์การรับสมัคร: มีผลการเรียนดีตามเกณฑ์ที่กำหนดของมหาวิทยาลัย และมีความประพฤติเหมาะสม"
		default:
			return "เกณฑ์การรับสมัคร: เป็นนิสิตที่มีคุณสมบัติตามประกาศของรางวัล มีผลงานหรือศักยภาพสอดคล้องกับวัตถุประสงค์ของรางวัล และส่งเอกสารครบถ้วนภายในกำหนด"
		}
	}

	templateBase := "http://localhost:9000/nisit-deeden-dev/awards/templates"
	awardTemplateMap := map[string]string{
		"ผลการเรียนดีเด่น":       "academic-excellence.pdf",
		"นักกิจกรรม":             "science-activity.pdf",
		"วิจัยพื้นฐาน":            "basic-research.pdf",
		"ความเป็นเลิศทางวิชาการ":  "academic-excellence-2567.pdf",
		"พัฒนาทักษะ":             "science-skill-development.pdf",
		"โครงงานดีเด่น":          "outstanding-project.pdf",
		"ความประพฤติดีเด่น":      "behavior-award.pdf",
		"นวัตกรรม":               "innovation-award.pdf",
		"ผู้นำเยาวชน":            "science-youth-leader.pdf",
		"สร้างสรรค์นวัตกรรม":     "creative-innovation.pdf",
		"นักวิจัยรุ่นใหม่":       "young-researcher.pdf",
	}
	resolveTemplateURL := func(name string) string {
		for keyword, file := range awardTemplateMap {
			if strings.Contains(name, keyword) {
				return fmt.Sprintf("%s/%s", templateBase, file)
			}
		}
		return ""
	}

	createAward := func(periodID uuid.UUID, name string, active bool) uuid.UUID {
		id := uuid.New()
		db.Create(&models.Award{
			AwardID:         id,
			CampusID:        1,
			AwardType:       "ทุนรัฐบาล/มหาลัย",
			AwardName:       name,
			IsActive:        active,
			Description:     buildAwardDescription(name),
			PeriodID:        periodID,
			TemplateFileURL: resolveTemplateURL(name),
			RequirementJSON: requirementJSON,
		})
		return id
	}

	var pastAwardIDs1 []uuid.UUID
	var pastAwardIDs2 []uuid.UUID
	var currentAwardIDs []uuid.UUID
	var futureAwardIDs []uuid.UUID

	for _, name := range []string{"ทุนผลการเรียนดีเด่น", "ทุนนักกิจกรรมวิทยาศาสตร์", "ทุนวิจัยพื้นฐาน"} {
		pastAwardIDs1 = append(pastAwardIDs1, createAward(pastPeriod1ID, name+" ปีการศึกษา 2565", false))
	}

	for _, name := range []string{"ทุนความเป็นเลิศทางวิชาการ", "ทุนพัฒนาทักษะวิทยาศาสตร์", "ทุนโครงงานดีเด่น"} {
		pastAwardIDs2 = append(pastAwardIDs2, createAward(pastPeriod2ID, name+" ปีการศึกษา 2566", false))
	}

	currentAwardIDs = append(currentAwardIDs,
		createAward(currentPeriodID, "รางวัลความประพฤติดีเด่น", true),
		createAward(currentPeriodID, "รางวัลด้านนวัตกรรม", true),
	)

	for _, name := range []string{"ทุนผู้นำเยาวชนวิทยาศาสตร์", "ทุนสร้างสรรค์นวัตกรรม", "ทุนนักวิจัยรุ่นใหม่"} {
		futureAwardIDs = append(futureAwardIDs, createAward(futurePeriodID, name+" ปีการศึกษา 2568", false))
	}

	// 6.1 ANNOUNCEMENT
	db.Create(&models.Announcement{
		AnnouncementID: uuid.New(),
		CreatedAt:      now,
		IsActive:       true,
		Title:          "ประกาศรับสมัครนิสิตดีเด่น ปีการศึกษา 2568",
		Description:    "คณะกรรมการพิจารณารางวัลนิสิตดีเด่น มหาวิทยาลัยเกษตรศาสตร์ วิทยาเขตบางเขน ขอเชิญนิสิตที่มีคุณสมบัติเหมาะสมสมัครเข้ารับการคัดเลือกนิสิตดีเด่น ปีการศึกษา 2568 โดยผู้สมัครต้องมีผลการเรียนและความประพฤติอยู่ในเกณฑ์ดี มีผลงานที่โดดเด่นด้านวิชาการ กิจกรรม หรือการสร้างประโยชน์ให้แก่มหาวิทยาลัยและสังคา พร้อมแนบเอกสารประกอบการสมัครให้ครบถ้วนภายในระยะเวลาที่กำหนด",
		CampusID:       1,
	})

	// 7. TEST USERS - ครบทุก Role เชื่อมกันทั้ง Flow
	// Flow: STUDENT → DEPARTMENT_HEAD → VICE_DEAN → DEAN → SD_STAFF → COMMITTEE → PRESIDENT → COMPLETED
	// ทั้งหมดอยู่ใต้: Campus 1 (บางเขน) → Faculty 20 (วิทยาศาสตร์) → Dept 01 (วิทยาการคอมพิวเตอร์)

	// กำหนด UUID ล่วงหน้าเพื่อใช้ในการอ้างอิง ApproveLog
	studentUID := uuid.New()
	student2UID := uuid.New()
	headUID := uuid.New()
	head2UID := uuid.New()
	sdUID := uuid.New()
	viceDeanUID := uuid.New()
	deanUID := uuid.New()
	committeeHeadUID := uuid.New()
	presidentUID := uuid.MustParse("39a0bd51-4ac6-4cdc-8f4e-bb535fe3298d")
	adminUID := uuid.New()

	log.Println("👤 Creating test users...")

	// 7.1 STUDENT (ภาควิทยาการคอมพิวเตอร์ - RefID: 12001)
	if err := db.Create(&models.User{
		UserID:      studentUID,
		Username:    "b6410500000",
		Email:       "anusit.sri@ku.th",
		Prefix:      "นาย",
		Fname:       "อนุสิทธิ์",
		Lname:       "ศรี",
		RefType:     models.RefDepartment,
		RefID:       "12001",
		RoleID:      roleMap["STUDENT"],
		DateOfBirth: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
	}).Error; err != nil {
		log.Printf("❌ Failed to create user anusit.sri@ku.th: %v", err)
	} else {
		log.Println("✅ Created user: anusit.sri@ku.th (STUDENT)")
	}

	// 7.2 DEPARTMENT_HEAD (ภาควิทยาการคอมพิวเตอร์ - RefID: 12001)
	if err := db.Create(&models.User{
		UserID:   headUID,
		Username: "head_csci",
		Email:    "anusit.srikhirin@gmail.com",
		Prefix:   "ผศ.ดร.",
		Fname:    "อนุสิทธิ์",
		Lname:    "ศรีคิรินทร์",
		RefType:  models.RefDepartment,
		RefID:    "12001",
		RoleID:   roleMap["DEPARTMENT_HEAD"],
	}).Error; err != nil {
		log.Printf("❌ Failed to create user anusit.srikhirin@gmail.com: %v", err)
	} else {
		log.Println("✅ Created user: anusit.srikhirin@gmail.com (DEPARTMENT_HEAD)")
	}

	// 7.2.1 STUDENT - nannapat.pu@ku.th (ภาควิทยาการคอมพิวเตอร์ - RefID: 12001)
	if err := db.Create(&models.User{
		UserID:      student2UID,
		Username:    "b6410500099",
		Email:       "nannapat.pu@ku.th",
		Prefix:      "นางสาว",
		Fname:       "นันท์นภัส",
		Lname:       "ภูริภัทรพันธุ์",
		RefType:     models.RefDepartment,
		RefID:       "12001",
		RoleID:      roleMap["STUDENT"],
		DateOfBirth: time.Date(2004, 1, 1, 0, 0, 0, 0, time.UTC),
	}).Error; err != nil {
		log.Printf("❌ Failed to create user nannapat.pu@ku.th: %v", err)
	} else {
		log.Println("✅ Created user: nannapat.pu@ku.th (STUDENT)")
	}

	// 7.2.2 DEPARTMENT_HEAD - nannapat16407@gmail.com (ภาควิทยาการคอมพิวเตอร์ - RefID: 12001)
	if err := db.Create(&models.User{
		UserID:   head2UID,
		Username: "head_csci_2",
		Email:    "nannapat16407@gmail.com",
		Prefix:   "ผศ.ดร.",
		Fname:    "อนุสิทธิ์",
		Lname:    "ศรีคิรินทร์",
		RefType:  models.RefDepartment,
		RefID:    "12001",
		RoleID:   roleMap["DEPARTMENT_HEAD"],
	}).Error; err != nil {
		log.Printf("❌ Failed to create user nannapat16407@gmail.com: %v", err)
	} else {
		log.Println("✅ Created user: nannapat16407@gmail.com (DEPARTMENT_HEAD)")
	}

	// 7.3 SD_STAFF (วิทยาเขตบางเขน - RefID: 10000)
	if err := db.Create(&models.User{
		UserID:   sdUID,
		Username: "sd_staff",
		Email:    "lukiasa369@gmail.com",
		Prefix:   "นาย",
		Fname:    "ลูคัส",
		Lname:    "ศิริวัฒนา",
		RefType:  models.RefCampus,
		RefID:    "10000",
		RoleID:   roleMap["SD_STAFF"],
	}).Error; err != nil {
		log.Printf("❌ Failed to create user lukiasa369@gmail.com: %v", err)
	} else {
		log.Println("✅ Created user: lukiasa369@gmail.com (SD_STAFF)")
	}

	// 7.4 VICE_DEAN (คณะวิทยาศาสตร์ - RefID: 12000)
	if err := db.Create(&models.User{
		UserID:   viceDeanUID,
		Username: "vdean_sci",
		Email:    "peekapoh@gmail.com",
		Prefix:   "รศ.ดร.",
		Fname:    "พีรพงศ์",
		Lname:    "พงศ์วัฒนา",
		RefType:  models.RefFaculty,
		RefID:    "12000",
		RoleID:   roleMap["VICE_DEAN"],
	}).Error; err != nil {
		log.Printf("❌ Failed to create user peekapoh@gmail.com: %v", err)
	} else {
		log.Println("✅ Created user: peekapoh@gmail.com (VICE_DEAN)")
	}

	// 7.5 DEAN (คณะวิทยาศาสตร์ - RefID: 12000)
	if err := db.Create(&models.User{
		UserID:   deanUID,
		Username: "dean_sci",
		Email:    "peekapoh2@gmail.com",
		Prefix:   "ศ.ดร.",
		Fname:    "พีรพงศ์",
		Lname:    "พงศ์วัฒน์",
		RefType:  models.RefFaculty,
		RefID:    "12000",
		RoleID:   roleMap["DEAN"],
	}).Error; err != nil {
		log.Printf("❌ Failed to create user peekapoh2@gmail.com: %v", err)
	} else {
		log.Println("✅ Created user: peekapoh2@gmail.com (DEAN)")
	}

	// 7.6 COMMITTEE_HEAD (วิทยาเขตบางเขน - RefID: 10000)
	if err := db.Create(&models.User{
		UserID:   committeeHeadUID,
		Username: "committee_head",
		Email:    "peekapoh9@gmail.com",
		Prefix:   "รศ.ดร.",
		Fname:    "ภาคภูมิ",
		Lname:    "เจริญชัย",
		RefType:  models.RefCampus,
		RefID:    "10000",
		RoleID:   roleMap["COMMITTEE_HEAD"],
	}).Error; err != nil {
		log.Printf("❌ Failed to create user peekapoh9@gmail.com: %v", err)
	} else {
		log.Println("✅ Created user: peekapoh9@gmail.com (COMMITTEE_HEAD)")
	}

	// 7.7 PRESIDENT (วิทยาเขตบางเขน - RefID: 10000)
	if err := db.Create(&models.User{
		UserID:      presidentUID,
		Username:    "president",
		Email:       "nannapat.puripat@gmail.com",
		Prefix:      "ศ.ดร.",
		Fname:       "อนุสิทธิ์",
		Lname:       "เอชดับบลิวพี",
		RefType:     models.RefCampus,
		RefID:       "10000",
		RoleID:      roleMap["PRESIDENT"],
		DateOfBirth: time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC),
	}).Error; err != nil {
		log.Printf("❌ Failed to create user nannapat.puripat@gmail.com: %v", err)
	} else {
		log.Println("✅ Created user: nannapat.puripat@gmail.com (PRESIDENT)")
	}

	// 7.8 ADMIN (วิทยาเขตบางเขน - RefID: 10000)
	if err := db.Create(&models.User{
		UserID:   adminUID,
		Username: "admin_main",
		Email:    "ku.t3ch@gmail.com",
		Prefix:   "นาย",
		Fname:    "กฤษณะ",
		Lname:    "เทค",
		RefType:  models.RefCampus,
		RefID:    "10000",
		RoleID:   roleMap["ADMIN"],
	}).Error; err != nil {
		log.Printf("❌ Failed to create user ku.t3ch@gmail.com: %v", err)
	} else {
		log.Println("✅ Created user: ku.t3ch@gmail.com (ADMIN)")
	}

	// 8. STAFF USERS (Heads per Dept - ภาคอื่นๆ)
	deptHeadFirstNames := []string{"วิชัย", "อนุชา", "กฤษณา", "ธีรพงษ์", "มานิตย์"}
	deptHeadLastNames := []string{"ศรีสมบัติ", "เจริญพร", "ภูวนาถ", "สิทธิชัย", "ธนะสาร"}
	for i, refID := range deptRefIDs {
		if refID == "12001" {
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
	// 9. นิสิตเพิ่มเติมในภาควิทยาการคอมพิวเตอร์ (12001) เพื่อให้ Department Head มี Request ให้ดู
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
			Email:       fmt.Sprintf("std.csci%d@ku.th", i),
			Prefix:      prefix,
			Fname:       firstNames[rand.Intn(len(firstNames))],
			Lname:       lastNames[rand.Intn(len(lastNames))],
			RefType:     models.RefDepartment,
			RefID:       "12001",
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
	// 10. REQUESTS BY PERIOD/STATUS
	// - อดีต 1: COMPLETED 10
	// - อดีต 2: COMPLETED 10
	// - ปัจจุบัน: สถานะครบทั้งหมด (pending อย่างละ 5, rejected อย่างละ 1)
	// ========================================================================
	log.Println("📋 Creating requests by period and required statuses...")

	sampleFileURL := "http://localhost:9000/nisit-deeden-dev/samples/General-Request.pdf"
	studentPool := append([]uuid.UUID{studentUID, student2UID}, extraStudentIDs...)

	// Helper: สร้าง Request + Attachment + ApproveLog โดยกำหนด createdAt ตรงกับ period
	createRequest := func(owner uuid.UUID, awardID uuid.UUID, status models.RequestStatus, createdAt time.Time, logs []models.ApproveLog) uuid.UUID {
		rid := uuid.New()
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

	completedLogs := func(base time.Time) []models.ApproveLog {
		return []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: base.AddDate(0, 0, 1)},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: base.AddDate(0, 0, 2)},
			{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "อนุมัติ", Time: base.AddDate(0, 0, 3)},
			{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusPendingCommittee, Comment: "อนุมัติ", Time: base.AddDate(0, 0, 4)},
			{ApproveID: uuid.New(), ApproverID: committeeHeadUID, Status: models.StatusPendingPresident, Comment: "อนุมัติ", Time: base.AddDate(0, 0, 5)},
			{ApproveID: uuid.New(), ApproverID: presidentUID, Status: models.StatusCompleted, Comment: "อนุมัติทุน", Time: base.AddDate(0, 0, 6)},
		}
	}

	// อดีต 1: 10 complete
	for i := 0; i < 10; i++ {
		createdAt := now.AddDate(-3, -5, i%20)
		createRequest(
			studentPool[i%len(studentPool)],
			pastAwardIDs1[i%len(pastAwardIDs1)],
			models.StatusCompleted,
			createdAt,
			completedLogs(createdAt),
		)
	}

	// อดีต 2: 10 complete
	for i := 0; i < 10; i++ {
		createdAt := now.AddDate(-2, -5, i%20)
		createRequest(
			studentPool[(i+3)%len(studentPool)],
			pastAwardIDs2[i%len(pastAwardIDs2)],
			models.StatusCompleted,
			createdAt,
			completedLogs(createdAt),
		)
	}

	// ปัจจุบัน: pending อย่างละ 5
	for i := 0; i < 5; i++ {
		base := now.AddDate(0, 0, -(i + 1))
		owner := studentPool[(i+1)%len(studentPool)]
		awardID := currentAwardIDs[i%len(currentAwardIDs)]

		createRequest(owner, awardID, models.StatusPendingHead, base, nil)

		createRequest(owner, awardID, models.StatusPendingViceDean, base.Add(-12*time.Hour), []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ ส่งรองคณบดี", Time: base.Add(-10 * time.Hour)},
		})

		createRequest(owner, awardID, models.StatusPendingDean, base.Add(-24*time.Hour), []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: base.Add(-22 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ ส่งคณบดี", Time: base.Add(-20 * time.Hour)},
		})

		createRequest(owner, awardID, models.StatusPendingSD, base.Add(-36*time.Hour), []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: base.Add(-34 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: base.Add(-32 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "อนุมัติ ส่ง SD", Time: base.Add(-30 * time.Hour)},
		})

		createRequest(owner, awardID, models.StatusPendingCommittee, base.Add(-48*time.Hour), []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: base.Add(-46 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: base.Add(-44 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "อนุมัติ", Time: base.Add(-42 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusPendingCommittee, Comment: "ตรวจครบ ส่งคณะกรรมการ", Time: base.Add(-40 * time.Hour)},
		})

		createRequest(owner, awardID, models.StatusPendingPresident, base.Add(-60*time.Hour), []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: base.Add(-58 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: base.Add(-56 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "อนุมัติ", Time: base.Add(-54 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusPendingCommittee, Comment: "ส่งคณะกรรมการ", Time: base.Add(-52 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: committeeHeadUID, Status: models.StatusPendingPresident, Comment: "คณะกรรมการอนุมัติ", Time: base.Add(-50 * time.Hour)},
		})
	}

	// ปัจจุบัน: rejected อย่างละ 1
	rejectBase := now.AddDate(0, 0, -9)
	ownerReject := studentPool[2]
	awardReject := currentAwardIDs[0]

	createRequest(ownerReject, awardReject, models.StatusRejectedHead, rejectBase, []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusRejectedHead, Comment: "เอกสารไม่ครบ", Time: rejectBase.Add(2 * time.Hour)},
	})

	createRequest(ownerReject, awardReject, models.StatusRejectedViceDean, rejectBase.AddDate(0, 0, 1), []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: rejectBase.AddDate(0, 0, 1).Add(1 * time.Hour)},
		{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusRejectedViceDean, Comment: "ไม่ผ่านเกณฑ์", Time: rejectBase.AddDate(0, 0, 1).Add(3 * time.Hour)},
	})

	createRequest(ownerReject, awardReject, models.StatusRejectedDean, rejectBase.AddDate(0, 0, 2), []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: rejectBase.AddDate(0, 0, 2).Add(1 * time.Hour)},
		{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: rejectBase.AddDate(0, 0, 2).Add(2 * time.Hour)},
		{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusRejectedDean, Comment: "ไม่อนุมัติ", Time: rejectBase.AddDate(0, 0, 2).Add(4 * time.Hour)},
	})

	createRequest(ownerReject, awardReject, models.StatusRejectedCommittee, rejectBase.AddDate(0, 0, 3), []models.ApproveLog{
		{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: rejectBase.AddDate(0, 0, 3).Add(1 * time.Hour)},
		{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: rejectBase.AddDate(0, 0, 3).Add(2 * time.Hour)},
		{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "อนุมัติ", Time: rejectBase.AddDate(0, 0, 3).Add(3 * time.Hour)},
		{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusPendingCommittee, Comment: "อนุมัติ", Time: rejectBase.AddDate(0, 0, 3).Add(4 * time.Hour)},
		{ApproveID: uuid.New(), ApproverID: committeeHeadUID, Status: models.StatusRejectedCommittee, Comment: "มติไม่อนุมัติ", Time: rejectBase.AddDate(0, 0, 3).Add(6 * time.Hour)},
	})

	// ปัจจุบัน: เพิ่ม NEEDS_DOCS และ COMPLETED เพื่อให้ครบทุกสถานะ
	for i := 0; i < 2; i++ {
		base := now.AddDate(0, 0, -(12 + i))
		createRequest(studentPool[5+i], currentAwardIDs[i%len(currentAwardIDs)], models.StatusNeedsDocs, base, []models.ApproveLog{
			{ApproveID: uuid.New(), ApproverID: headUID, Status: models.StatusPendingViceDean, Comment: "อนุมัติ", Time: base.Add(1 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: viceDeanUID, Status: models.StatusPendingDean, Comment: "อนุมัติ", Time: base.Add(2 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: deanUID, Status: models.StatusPendingSD, Comment: "อนุมัติ", Time: base.Add(3 * time.Hour)},
			{ApproveID: uuid.New(), ApproverID: sdUID, Status: models.StatusNeedsDocs, Comment: "ขอเอกสารเพิ่มเติม", Time: base.Add(4 * time.Hour)},
		})
	}

	for i := 0; i < 5; i++ {
		createdAt := now.AddDate(0, 0, -(20 + i))
		createRequest(studentPool[(i+7)%len(studentPool)], currentAwardIDs[i%len(currentAwardIDs)], models.StatusCompleted, createdAt, completedLogs(createdAt))
	}

	log.Printf("✅ Seeded periods(4), awards(11), requests: past1 completed=10, past2 completed=10, current pending(each)=5, rejected(each)=1")
}
