package rest

type Handler struct {
    User *UserHandler
    Auth *AuthHandler
    SD   *SDHandler
    Student *StudentHandler
    DepartmentHead *DepartmentHeadHandler
}

func ProvideHandler(user *UserHandler, auth *AuthHandler, sd *SDHandler, student *StudentHandler, departmentHead *DepartmentHeadHandler) *Handler {
    return &Handler{
        User: user,
        Auth: auth,
        SD:   sd,
        Student: student,
        DepartmentHead: departmentHead,
    }
}