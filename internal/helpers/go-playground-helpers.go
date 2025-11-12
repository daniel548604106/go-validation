package helpers

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	validator "github.com/go-playground/validator/v10"
)

var (
	// phoneRegex matches common phone number formats
	phoneRegexPattern = regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)
)

// ============================================================================
// GO-PLAYGROUND/VALIDATOR REUSABLE VALIDATORS
// ============================================================================

// RegisterCommonValidators registers common reusable validators for go-playground/validator
// Call this once during application initialization
func RegisterCommonValidators(v *validator.Validate) {
	// Register phone validator
	v.RegisterValidation("phone", validatePhone)
	
	// Register strong password validator
	v.RegisterValidation("strong_password", validateStrongPassword)
	
	// Register custom tag name function to use json tag names in error messages
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
}

// ============================================================================
// CUSTOM VALIDATORS
// ============================================================================

// validatePhone validates phone numbers
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	return phoneRegexPattern.MatchString(phone)
}

// validateStrongPassword validates that password has uppercase, lowercase, and digit
func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	hasUpper := false
	hasLower := false
	hasDigit := false
	
	for _, char := range password {
		if char >= 'A' && char <= 'Z' {
			hasUpper = true
		}
		if char >= 'a' && char <= 'z' {
			hasLower = true
		}
		if char >= '0' && char <= '9' {
			hasDigit = true
		}
	}
	
	return hasUpper && hasLower && hasDigit
}

// ============================================================================
// COMMON VALIDATION TAG CONSTANTS
// ============================================================================

// These constants can be used in struct tags to ensure consistency
const (
	// Email validation tag
	TagEmail = "required,email"
	
	// Email optional validation tag
	TagEmailOptional = "omitempty,email"
	
	// Name validation tag (3-100 characters)
	TagName = "required,min=3,max=100"
	
	// Password validation tag (8-100 characters)
	TagPassword = "required,min=8,max=100"
	
	// Strong password validation tag
	TagStrongPassword = "required,min=8,max=100,strong_password"
	
	// Phone validation tag
	TagPhone = "required,phone"
	
	// Phone optional validation tag
	TagPhoneOptional = "omitempty,phone"
	
	// Gender validation tag
	TagGender = "omitempty,oneof=male female other"
	
	// URL validation tag
	TagURL = "required,url"
	
	// URL optional validation tag
	TagURLOptional = "omitempty,url"
)

// ============================================================================
// ERROR MESSAGE FORMATTERS
// ============================================================================

// FormatValidationError formats a validation error with consistent messages
// This ensures the same error messages across all structs
func FormatValidationError(err validator.FieldError) string {
	field := err.Field()
	tag := err.Tag()
	param := err.Param()
	
	// Use consistent error messages
	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, param)
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, param)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	case "phone":
		return fmt.Sprintf("%s must be a valid phone number", field)
	case "eqfield":
		return fmt.Sprintf("%s must match %s", field, param)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, param)
	case "strong_password":
		return fmt.Sprintf("%s must contain at least one uppercase letter, one lowercase letter, and one digit", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// FormatValidationErrors formats multiple validation errors into a single string
func FormatValidationErrors(errs validator.ValidationErrors) string {
	var messages []string
	for _, err := range errs {
		messages = append(messages, FormatValidationError(err))
	}
	return strings.Join(messages, "; ")
}

// ============================================================================
// VALIDATION TAG BUILDERS (For dynamic tag generation)
// ============================================================================

// BuildEmailTag returns email validation tag string
func BuildEmailTag(required bool) string {
	if required {
		return TagEmail
	}
	return TagEmailOptional
}

// BuildLengthTag returns length validation tag string
func BuildLengthTag(required bool, min, max int) string {
	var parts []string
	if required {
		parts = append(parts, "required")
	} else {
		parts = append(parts, "omitempty")
	}
	parts = append(parts, fmt.Sprintf("min=%d", min), fmt.Sprintf("max=%d", max))
	return strings.Join(parts, ",")
}

// BuildOneOfTag returns oneof validation tag string
func BuildOneOfTag(required bool, values ...string) string {
	var parts []string
	if required {
		parts = append(parts, "required")
	} else {
		parts = append(parts, "omitempty")
	}
	parts = append(parts, "oneof="+strings.Join(values, " "))
	return strings.Join(parts, ",")
}

