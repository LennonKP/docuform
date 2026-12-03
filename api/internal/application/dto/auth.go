package dto

type SignupDto struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
}

type SigninDto struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
