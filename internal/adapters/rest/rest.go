package rest

type Handler struct {
    User *UserHandler
    Auth *AuthHandler
    SD   *SDHandler
}

func ProvideHandler(user *UserHandler, auth *AuthHandler, sd *SDHandler) *Handler {
    return &Handler{
        User: user,
        Auth: auth,
        SD:   sd,
    }
}