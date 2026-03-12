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
            AwardID:     id,
            CampusID:    1,
            AwardType:   "ทุนรัฐบาล/มหาลัย",
            AwardName:   name + " ประจำปี 2569",
            IsActive:    true,
            Description: "รายละเอียดทุน " + name,
            PeriodID:    periodID,
            TemplateFileURL: "https://meepos.s3.ap-southeast-1.amazonaws.com/awards/templates/General-Request.pdf",
            RequirementJSON: `[{"label":"ภาพถ่าย","type":"image","required":true,"extensions":["png"]},{"label":"SIGNED_BY_STUDENT","type":"file","required":true,"extensions":["pdf"]}]`,
        })
        awardIDs = append(awardIDs, id)
    }

    // 7. SPECIFIC TEST USERS (Updated RefID to 5 Digits)
    // 7.1 Students in Comp Eng (RefID: 11001)
    db.Create(&models.User{
        UserID:      uuid.New(),
        Username:    "b6410500000",
        Email:       "pachara.pro@ku.th",
        Prefix:      "นาย",
        Fname:       "Pachara",
        Lname:       "Pro",
        RefType:     models.RefDepartment,
        RefID:       "11001", // 1-10-01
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
        RefID:       "11001", 
        RoleID:      roleMap["STUDENT"],
        DateOfBirth: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
    })
    
    // 7.2 SD Admin (RefID "10000" for Campus 1)
    db.Create(&models.User{
        UserID:   uuid.New(),
        Username: "sd_admin",
        Email:    "sd@ku.th",
        Prefix:   "เจ้าหน้าที่",
        Fname:    "SD",
        Lname:    "Admin",
        RefType:  models.RefCampus,
        RefID:    "10000",
        RoleID:   roleMap["SD_STAFF"],
    })

    // 7.3 Department Head (RefID "11001" for Comp Eng)
    db.Create(&models.User{
        UserID:   uuid.New(),
        Username: "head_cpe",
        Email:    "pleng0789@gmail.com",
        Prefix:   "ผศ.ดร.",
        Fname:    "Head",
        Lname:    "CPE",
        RefType:  models.RefDepartment,
        RefID:    "11001", 
        RoleID:   roleMap["DEPARTMENT_HEAD"],
    })

    // Pleng (SD STAFF - 10000)
    db.Create(&models.User{
        UserID:   uuid.New(),
        Username: "pleng_sd",
        Email:    "pacharaprompang1@gmail.com",
        Prefix:   "ผศ.ดร.",
        Fname:    "Pachara",
        Lname:    "Prompang",
        RefType:  models.RefCampus,
        RefID:    "10000",
        RoleID:   roleMap["SD_STAFF"],
    })

    // Pleng (ADMIN - 10000)
    db.Create(&models.User{
        UserID:   uuid.New(),
        Username: "pleng_admin",
        Email:    "pleng0071@gmail.com",
        RefType:  models.RefCampus,
        RefID:    "10000",
        RoleID:   roleMap["ADMIN"],
    })

    // 8. STAFF USERS (Heads per Dept)
    for i, refID := range deptRefIDs {
        db.Create(&models.User{
            UserID:   uuid.New(),
            Username: fmt.Sprintf("head_%s", refID),
            Email:    fmt.Sprintf("head%s@ku.th", refID),
            Prefix:   "ผศ.ดร.",
            Fname:    "หัวหน้าภาค",
            Lname:    deptNames[i],
            RefType:  models.RefDepartment,
            RefID:    refID,
            RoleID:   roleMap["DEPARTMENT_HEAD"],
        })
    }

	// คณบดีคณะวิศวะ (RefID: 11000)
    db.Create(&models.User{
        UserID:   uuid.New(),
        Username: "dean_eng",
        Email:    "dean.eng@ku.th",
        Prefix:   "ศ.ดร.",
        Fname:    "Dean",
        Lname:    "Engineering",
        RefType:  models.RefFaculty,
        RefID:    "11000",
        RoleID:   roleMap["DEAN"],
    })

    // รองคณบดีคณะวิศวะ (RefID: 11000)
    db.Create(&models.User{
        UserID:   uuid.New(),
        Username: "vdean_eng",
        Email:    "vdean.eng@ku.th",
        Prefix:   "รศ.ดร.",
        Fname:    "Vice Dean",
        Lname:    "Academic",
        RefType:  models.RefFaculty,
        RefID:    "11000",
        RoleID:   roleMap["VICE_DEAN"],
    })

    // 9. MASSIVE STUDENTS & REQUESTS
    firstNames := []string{"สมชาย", "สมหญิง", "ธนา", "รัตนา", "ปกรณ์", "วรัญญา", "ชัยพล", "นภัสสร"}
    lastNames := []string{"ใจดี", "มุ่งมั่น", "รักเรียน", "แสงทอง", "วิจิตร", "พานิช"}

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
                Status: statusPool[rand.Intn(len(statusPool))], CreatedAt: createdAt,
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
