package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"time"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/db"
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
	var deptIDs []int
	for i, name := range deptNames {
		id := 101 + i
		db.Create(&models.Department{FacultyID: 10, DepartmentID: id, DepartmentName: name, IsActive: true})
		deptIDs = append(deptIDs, id)
	}

	// 4. PERIODS (Current and Future)
	periodID := uuid.New()
	db.Create(&models.Period{
		PeriodID:     periodID,
		AcademicYear: 2026,
		Semester:     2,
		PeriodStart:  time.Now().AddDate(0, -1, 0),
		PeriodEnd:    time.Now().AddDate(0, 1, 0),
		CampusID:     1,
	})

	// 5. ROLES (Create for each level)
	roleMap := make(map[string]uuid.UUID)
	roleNames := []string{"STUDENT", "DEPARTMENT_HEAD", "VICE_DEAN", "DEAN", "SD_STAFF", "COMMITTEE", "PRESIDENT", "ADMIN"}
	for _, name := range roleNames {
		id := uuid.New()
		db.Create(&models.Role{RoleID: id, RoleName: name, RefType: models.RefCampus, RefID: 1})
		roleMap[name] = id
	}

	// 6. AWARDS
	awardTypes := []string{"ทุนเรียนดี", "ทุนกิจกรรมเด่น", "ทุนวิจัยนิสิต", "ทุนช่วยเหลือฉุกเฉิน"}
	var awardIDs []uuid.UUID
	for _, name := range awardTypes {
		id := uuid.New()
		db.Create(&models.Award{
			AwardID:     id,
			CampusID:    1,
			AwardType:   "ทุนรัฐบาล/มหาลัย",
			AwardName:   name + " ประจำปี 2569",
			IsActive:    true,
			Description: "รายละเอียดทุน " + name,
			PeriodID:    periodID,
		})
		awardIDs = append(awardIDs, id)
	}

	// 7. SPECIFIC TEST USERS
	// 7.1 Student (pachara.pro@ku.th)
	db.Create(&models.User{
		UserID:      uuid.New(),
		Username:    "b6410500000",
		Email:       "pachara.pro@ku.th",
		Prefix:      "นาย",
		Fname:       "Pachara",
		Lname:       "Pro",
		RefType:     models.RefDepartment,
		RefID:       "101", // Computer Engineering
		RoleID:      roleMap["STUDENT"],
		DateOfBirth: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
	})

	db.Create(&models.User{
        UserID:      uuid.New(),
        Username:    "b6610450960",
        Email:       "nannapat.pu@ku.th",
        Prefix:      "นางสาว",
        Fname:       "Nannapat",
        Lname:       "Puripatpun",
        RefType:     models.RefDepartment,
        RefID:       "101", // Computer Engineering
        RoleID:      roleMap["STUDENT"],
        DateOfBirth: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
    })
	
	// 7.2 Admin & SD (sd@ku.th)
	db.Create(&models.User{
		UserID:   uuid.New(),
		Username: "sd_admin",
		Email:    "sd@ku.th",
		Prefix:   "เจ้าหน้าที่",
		Fname:    "SD",
		Lname:    "Admin",
		RefType:  models.RefCampus,
		RefID:    "1",
		RoleID:   roleMap["SD_STAFF"],
	})

	// 7.3 Department Head (head@ku.th)
	db.Create(&models.User{
		UserID:   uuid.New(),
		Username: "head_cpe",
		Email:    "pleng0789@gmail.com",
		Prefix:   "ผศ.ดร.",
		Fname:    "Head",
		Lname:    "CPE",
		RefType:  models.RefDepartment,
		RefID:    "101", // Computer Engineering
		RoleID:   roleMap["DEPARTMENT_HEAD"],
	})

	db.Create(&models.User{
		UserID:   uuid.New(),
		Username: "pleng",
		Email:    "pacharaprompang1@gmail.com",
		Prefix:   "ผศ.ดร.",
		Fname:    "Pachara",
		Lname:    "Prompang",
		RefType:  models.RefDepartment,
		RefID:    "101", // Computer Engineering
		RoleID:   roleMap["SD_STAFF"],
	})

		db.Create(&models.User{
		UserID:   uuid.New(),
		Username: "pleng",
		Email:    "pleng0071@gmail.com",
		Prefix:   "",
		Fname:    "Pleng",
		Lname:    "Pleng",
		RefType:  models.RefDepartment,
		RefID:    "101", // Computer Engineering
		RoleID:   roleMap["ADMIN"],
	})

	// 8. STAFF USERS (Heads per Dept)
	for _, dID := range deptIDs {
		db.Create(&models.User{
			UserID:   uuid.New(),
			Username: fmt.Sprintf("head_%d", dID),
			Email:    fmt.Sprintf("head%d@ku.th", dID),
			Prefix:   "ผศ.ดร.",
			Fname:    "หัวหน้าภาค",
			Lname:    strconv.Itoa(dID),
			RefType:  models.RefDepartment,
			RefID:    strconv.Itoa(dID),
			RoleID:   roleMap["DEPARTMENT_HEAD"],
		})
	}

	// 9. MASSIVE STUDENTS & REQUESTS
	firstNames := []string{"สมชาย", "สมหญิง", "ธนา", "รัตนา", "ปกรณ์", "วรัญญา", "ชัยพล", "นภัสสร", "กิตติ", "สิรินธร"}
	lastNames := []string{"ใจดี", "มุ่งมั่น", "รักเรียน", "แสงทอง", "วิจิตร", "พานิช", "พงษ์ไทย", "คงกระพัน"}

	log.Printf("👨‍🎓 Seeding 200 students and random requests...")

	// Status pool for random generation - widened to include all stages
	statusPool := []models.RequestStatus{
		models.StatusPendingHead, models.StatusPendingViceDean,
		models.StatusPendingDean, models.StatusPendingSD,
		models.StatusPendingCommittee, models.StatusPendingPresident,
		models.StatusNeedsDocs,
		models.StatusRejectedHead, models.StatusRejectedViceDean,
		models.StatusRejectedDean, models.StatusRejectedCommittee,
	}

	for i := 1; i <= 200; i++ {
		studentID := uuid.New()
		randomDept := deptIDs[rand.Intn(len(deptIDs))]

		student := models.User{
			UserID:      studentID,
			Username:    fmt.Sprintf("b%d", 66000000+i),
			Email:       fmt.Sprintf("std%d@ku.th", i),
			Prefix:      "นาย/นางสาว",
			Fname:       firstNames[rand.Intn(len(firstNames))],
			Lname:       lastNames[rand.Intn(len(lastNames))],
			RefType:     models.RefDepartment,
			RefID:       strconv.Itoa(randomDept),
			RoleID:      roleMap["STUDENT"],
			DateOfBirth: time.Date(2004, 1, 1, 0, 0, 0, 0, time.UTC),
		}
		db.Create(&student)

		// 0 to 3 requests per student
		numRequests := rand.Intn(4)
		for j := 0; j < numRequests; j++ {
			requestID := uuid.New()
			randomStatus := statusPool[rand.Intn(len(statusPool))]

			// Date within last 6 months (approx 180 days)
			hoursAgo := rand.Intn(24 * 180)
			createdAt := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)

			db.Create(&models.Request{
				RequestID:    requestID,
				CampusID:     1,
				RequestOwner: studentID,
				AwardID:      awardIDs[rand.Intn(len(awardIDs))],
				Status:       randomStatus,
				CreatedAt:    createdAt,
			})

			db.Create(&models.Attachment{
				RequestID:    requestID,
				AttachmentID: uuid.New(),
				FileType:     "application/pdf",
				FileURL:      "https://meepos.s3.ap-southeast-1.amazonaws.com/applications/d94c0ea5-117c-487b-b81a-7120b917d752/General-Request.pdf/General-Request.pdf",
				CreatedAt:    createdAt,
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
