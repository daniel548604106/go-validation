package user

// GoPlaygroundUser uses struct tags with reusable tag constants from helpers
// This ensures consistent validation rules across all structs
// See internal/helpers/go-playground-helpers.go for tag constants like helpers.TagEmail
type GoPlaygroundUser struct {
	Name           string `json:"name" validate:"required,min=3,max=100"` // or use helpers.TagName
	Gender         string `json:"gender" validate:"omitempty,oneof=male female other"` // or use helpers.TagGender
	Email          string `json:"email" validate:"required,email"` // or use helpers.TagEmail
	Password       string `json:"password" validate:"required,min=8,max=100"` // or use helpers.TagPassword
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
}

type OzzoUser struct {
	Name           string `json:"name"`
	Gender         string `json:"gender"`
	Email          string `json:"email"`
	Password       string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

// ZogUser struct for zog validation
// zog uses schema-based validation where rules are defined separately
type ZogUser struct {
	Name           string `json:"name"`
	Gender         string `json:"gender"`
	Email          string `json:"email"`
	Password       string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}


type ZogPost struct {
	Title string `json:"title"`
	Content string `json:"content"`
}