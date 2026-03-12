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
		"\"Period\"", "\"Campus\"",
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
	// Flow: STUDENT → DEPARTMENT_HEAD → SD_STAFF → VICE_DEAN → DEAN → COMMITTEE_HEAD → PRESIDENT
	// ทั้งหมดอยู่ใต้: Campus 1 (บางเขน) → Faculty 10 (วิศวกรรมศาสตร์) → Dept 01 (วิศวกรรมคอมพิวเตอร์)

	// 7.1 STUDENT (ภาควิศวกรรมคอมพิวเตอร์ - RefID: 11001)
	db.Create(&models.User{
		UserID:      uuid.New(),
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
		UserID:   uuid.New(),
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
		UserID:   uuid.New(),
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
		UserID:   uuid.New(),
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
		UserID:   uuid.New(),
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
		UserID:   uuid.New(),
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
		UserID:   uuid.New(),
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
			continue // ข้าม ภาคคอม เพราะสร้างไว้ข้างบนแล้ว (7.2)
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

	// 9. MASSIVE STUDENTS & REQUESTS
	firstNames := []string{"ณัฐพล", "กมลชนก", "ธนกฤต", "พิมพ์ลภัส", "ภูมิพัฒน์", "ชลธิชา", "ศุภกร", "ปาริฉัตร", "กิตติพงศ์", "อรวรรณ"}
	lastNames := []string{"สุขสมบูรณ์", "เตชะวัฒนา", "ศรีสุวรรณ", "พงศ์ภัทรา", "วัฒนสิน", "อมรเทพ", "จิรภัทร์", "ธนาศิลป์"}

	log.Printf("👨‍🎓 Seeding 200 students with 5-digit RefIDs...")
	statusPool := []models.RequestStatus{
		models.StatusPendingHead, models.StatusPendingSD, models.StatusPendingDean, models.StatusNeedsDocs,
	}

	for i := 1; i <= 20; i++ {
		studentID := uuid.New()
		randomRefID := deptRefIDs[rand.Intn(len(deptRefIDs))]

		db.Create(&models.User{
			UserID:      studentID,
			Username:    fmt.Sprintf("b%d", 66000000+i),
			Email:       fmt.Sprintf("std%d@ku.th", i),
			Prefix:      "นาย",
			Fname:       firstNames[rand.Intn(len(firstNames))],
			Lname:       lastNames[rand.Intn(len(lastNames))],
			RefType:     models.RefDepartment,
			RefID:       randomRefID,
			RoleID:      roleMap["STUDENT"],
			DateOfBirth: time.Date(2004, 1, 1, 0, 0, 0, 0, time.UTC),
		})

		// Requests
		for j := 0; j < rand.Intn(3); j++ {
			rid := uuid.New()
			createdAt := time.Now().Add(-time.Duration(rand.Intn(24*180)) * time.Hour)
			db.Create(&models.Request{
				RequestID: rid, CampusID: 1, RequestOwner: studentID,
				AwardID: awardIDs[rand.Intn(len(awardIDs))],
				Status:  statusPool[rand.Intn(len(statusPool))], CreatedAt: createdAt,
			})
			db.Create(&models.Attachment{
				RequestID: rid, AttachmentID: uuid.New(), FileType: "application/pdf",
				FileURL: "https://meepos.s3.ap-southeast-1.amazonaws.com/samples/General-Request.pdf",
			})
		}
	}

	// Add specific requests for the test user (pachara.pro@ku.th)
	testUserRequests := 5
	log.Printf("Creating %d requests for test user (pachara.pro@ku.th)...", testUserRequests)

	// We need the UserID for pachara.pro which was created earlier but not captured in a variable
	// We can query it or just rely on the fact that we created 'pachara.pro@ku.th' earlier
	// Ideally we should have captured the UUID.
	// Since we didn't, we will just query for it.
	var testUser models.User
	if err := db.Where("email = ?", "pachara.pro@ku.th").First(&testUser).Error; err == nil {
		for k := 0; k < testUserRequests; k++ {
			requestID := uuid.New()
			randomStatus := statusPool[rand.Intn(len(statusPool))]
			createdAt := time.Now().Add(-time.Duration(rand.Intn(24*30)) * time.Hour) // Last 30 days

			db.Create(&models.Request{
				RequestID:    requestID,
				CampusID:     1,
				RequestOwner: testUser.UserID,
				AwardID:      awardIDs[rand.Intn(len(awardIDs))],
				Status:       randomStatus,
				CreatedAt:    createdAt,
			})

			db.Create(&models.Attachment{
				RequestID:    requestID,
				AttachmentID: uuid.New(),
				FileType:     "application/pdf",
				FileURL:      "https://storage.ku.th/files/transcript.pdf",
				CreatedAt:    createdAt,
			})
		}
	} else {
		log.Printf("Warning: Test user not found for assigning requests: %v", err)
	}
}
