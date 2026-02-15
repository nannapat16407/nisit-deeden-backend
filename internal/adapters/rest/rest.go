package rest

type Handler struct {
    User *UserHandler
    Auth *AuthHandler
    SD   *SDHandler
    Student *StudentHandler
    DepartmentHead *DepartmentHeadHandler
    Request *RequestHandler
    University *UniversityHandler
}

func ProvideHandler(user *UserHandler, auth *AuthHandler, sd *SDHandler, student *StudentHandler, departmentHead *DepartmentHeadHandler, request *RequestHandler, university *UniversityHandler) *Handler {
    return &Handler{
        User: user,
        Auth: auth,
        SD:   sd,
        Student: student,
        DepartmentHead: departmentHead,
        Request: request,
        University: university,
    }
}