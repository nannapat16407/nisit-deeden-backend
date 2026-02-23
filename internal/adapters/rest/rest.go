package rest

type Handler struct {
    User *UserHandler
    Auth *AuthHandler
    SD   *SDHandler
    Student *StudentHandler
    DepartmentHead *DepartmentHeadHandler
    Request *RequestHandler
    University *UniversityHandler
    Committee *CommitteeHandler
    President *PresidentHandler
    Upload *UploadHandler
    Admin *AdminHandler
}

func ProvideHandler(user *UserHandler, auth *AuthHandler, sd *SDHandler, student *StudentHandler, departmentHead *DepartmentHeadHandler, request *RequestHandler, university *UniversityHandler, committee *CommitteeHandler, president *PresidentHandler, upload *UploadHandler, admin *AdminHandler) *Handler {
    return &Handler{
        User: user,
        Auth: auth,
        SD:   sd,
        Student: student,
        DepartmentHead: departmentHead,
        Request: request,
        University: university,
        Committee: committee,
        President: president,
        Upload: upload,
        Admin: admin,
    }
}