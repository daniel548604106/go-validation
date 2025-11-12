package user

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/daniel548604106/go-validation/internal/helpers"
	validator "github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
	
	// Register common validators using helpers - ensures consistency across the app
	helpers.RegisterCommonValidators(validate)
	
	// Register custom validation for password match (alternative to eqfield)
	validate.RegisterValidation("password_match", validatePasswordMatch)
}

// validatePasswordMatch is a custom validator that checks if ConfirmPassword matches Password
func validatePasswordMatch(fl validator.FieldLevel) bool {
	confirmPassword := fl.Field().String()
	
	// Get the parent struct
	parent := fl.Parent()
	if parent.Kind() == reflect.Ptr {
		parent = parent.Elem()
	}
	
	// Get the Password field
	passwordField := parent.FieldByName("Password")
	if !passwordField.IsValid() {
		return false
	}
	
	password := passwordField.String()
	return confirmPassword == password
}

// ValidateUser validates a User struct using go-playground/validator
// This uses struct tags for declarative validation
func ValidateUser(user *GoPlaygroundUser) error {
	err := validate.Struct(user)
	if err != nil {
		// Format validation errors in a user-friendly way
		var errMsgs []string
		for _, err := range err.(validator.ValidationErrors) {
			errMsgs = append(errMsgs, formatValidationError(err))
		}
		return fmt.Errorf("validation failed: %s", strings.Join(errMsgs, "; "))
	}
	return nil
}

// formatValidationError formats a validation error into a readable message
// Now uses helper function for consistent error messages
func formatValidationError(err validator.FieldError) string {
	return helpers.FormatValidationError(err)
}