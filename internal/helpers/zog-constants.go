package helpers

// ============================================================================
// ZOG VALIDATION ERROR MESSAGES
// ============================================================================
// All error messages for zog validation are organized in a struct for better
// code completion and grouping. Use helpers.ZogErrors.Email.Required, etc.

// ZogErrors contains all zog validation error messages organized by category
// This struct-based approach provides better IDE autocomplete and organization
var ZogErrors = struct {
	// Email validation errors
	Email struct {
		Required string
		Invalid  string
	}

	// Name validation errors
	Name struct {
		Required string
		MinLength string
		MaxLength string
	}

	// Password validation errors
	Password struct {
		Required string
		MinLength string
		MaxLength string
		Upper    string
		Digit    string
	}

	// Confirm password validation errors
	ConfirmPassword struct {
		Required  string
		MinLength string
		MaxLength string
		Mismatch  string
		MismatchFormatted string // Pre-formatted with field name
	}

	// Gender validation errors
	Gender struct {
		Invalid string
	}

	// Phone validation errors
	Phone struct {
		Required string
		Invalid  string
	}

	// URL validation errors
	URL struct {
		Required string
		Invalid  string
	}

	// General validation errors
	General struct {
		ValidationFailed string
	}

	Post struct {
		Title struct {
			Required string
			MinLength string
			MaxLength string
		}
		Content struct {
			Required string
			MinLength string
			MaxLength string
		}
	}
}{
	Email: struct {
		Required string
		Invalid  string
	}{
		Required: "email is required",
		Invalid:  "email must be a valid email address",
	},

	Name: struct {
		Required string
		MinLength string
		MaxLength string
	}{
		Required:  "name is required",
		MinLength: "name must be at least 3 characters",
		MaxLength: "name must be at most 100 characters",
	},

	Password: struct {
		Required string
		MinLength string
		MaxLength string
		Upper    string
		Digit    string
	}{
		Required:  "password is required",
		MinLength: "password must be at least 8 characters",
		MaxLength: "password must be at most 100 characters",
		Upper:     "password must contain at least one uppercase letter",
		Digit:     "password must contain at least one digit",
	},

	ConfirmPassword: struct {
		Required  string
		MinLength string
		MaxLength string
		Mismatch  string
		MismatchFormatted string
	}{
		Required:          "confirm password is required",
		MinLength:         "confirm password must be at least 8 characters",
		MaxLength:         "confirm password must be at most 100 characters",
		Mismatch:          "confirm password must match password",
		MismatchFormatted: "confirm_password: confirm password must match password",
	},

	Gender: struct {
		Invalid string
	}{
		Invalid: "gender must be one of: male, female, other",
	},

	Phone: struct {
		Required string
		Invalid  string
	}{
		Required: "phone is required",
		Invalid:  "phone must be a valid phone number",
	},

	URL: struct {
		Required string
		Invalid  string
	}{
		Required: "url is required",
		Invalid:  "url must be a valid URL",
	},

	General: struct {
		ValidationFailed string
	}{
		ValidationFailed: "validation failed",
	},

	Post : struct {
		Title struct {
			Required string
			MinLength string
			MaxLength string
		}
		Content struct {
			Required string
			MinLength string
			MaxLength string
		}
	}{
		Title: struct {
			Required string
			MinLength string
			MaxLength string
		}{
			Required: "title is required",
			MinLength: "title must be at least 3 characters",
			MaxLength: "title must be at most 100 characters",
		},
		Content: struct {
			Required string
			MinLength string
			MaxLength string
		}{
			Required: "content is required",
			MinLength: "content must be at least 10 characters",
			MaxLength: "content must be at most 1000 characters",
		},
	},
}

// ============================================================================
// BACKWARD COMPATIBILITY - Legacy constants
// ============================================================================
// These are kept for backward compatibility but new code should use ZogErrors struct

const (
	// Email validation messages (deprecated: use ZogErrors.Email.*)
	ZogErrEmailRequired = "email is required"
	ZogErrEmailInvalid  = "email must be a valid email address"

	// Name validation messages (deprecated: use ZogErrors.Name.*)
	ZogErrNameRequired  = "name is required"
	ZogErrNameMinLength = "name must be at least 3 characters"
	ZogErrNameMaxLength = "name must be at most 100 characters"

	// Password validation messages (deprecated: use ZogErrors.Password.*)
	ZogErrPasswordRequired  = "password is required"
	ZogErrPasswordMinLength = "password must be at least 8 characters"
	ZogErrPasswordMaxLength = "password must be at most 100 characters"
	ZogErrPasswordUpper     = "password must contain at least one uppercase letter"
	ZogErrPasswordDigit     = "password must contain at least one digit"

	// Confirm password validation messages (deprecated: use ZogErrors.ConfirmPassword.*)
	ZogErrConfirmPasswordRequired         = "confirm password is required"
	ZogErrConfirmPasswordMinLength        = "confirm password must be at least 8 characters"
	ZogErrConfirmPasswordMaxLength        = "confirm password must be at most 100 characters"
	ZogErrConfirmPasswordMismatch         = "confirm password must match password"
	ZogErrConfirmPasswordMismatchFormatted = "confirm_password: confirm password must match password"

	// Gender validation messages (deprecated: use ZogErrors.Gender.*)
	ZogErrGenderInvalid = "gender must be one of: male, female, other"

	// Phone validation messages (deprecated: use ZogErrors.Phone.*)
	ZogErrPhoneRequired = "phone is required"
	ZogErrPhoneInvalid  = "phone must be a valid phone number"

	// URL validation messages (deprecated: use ZogErrors.URL.*)
	ZogErrURLRequired = "url is required"
	ZogErrURLInvalid  = "url must be a valid URL"

	// General validation messages (deprecated: use ZogErrors.General.*)
	ZogErrValidationFailed = "validation failed"
)

