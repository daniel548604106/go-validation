package helpers

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

var (
	// phoneRegex matches common phone number formats
	phoneRegex = regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)
)

// ============================================================================
// OZZO-VALIDATION REUSABLE RULES
// ============================================================================

// Common validation rules that can be reused across different structs
// These return validation.Rule which can be composed together

// EmailRule returns reusable validation rules for email fields
// Usage: validation.Field(&user.Email, EmailRule()...)
// Note: Returns a slice of rules that can be spread in validation.Field()
func EmailRule() []validation.Rule {
	return []validation.Rule{
		validation.Required.Error("email is required"),
		is.Email.Error("email must be a valid email address"),
	}
}

// EmailRuleOptional returns a validation rule for optional email fields
// Usage: validation.Field(&user.Email, EmailRuleOptional()...)
func EmailRuleOptional() []validation.Rule {
	return []validation.Rule{
		validation.By(func(value interface{}) error {
			if str, ok := value.(string); ok {
				if str != "" {
					return validation.Validate(str, is.Email.Error("email must be a valid email address"))
				}
			}
			return nil
		}),
	}
}

// NameRule returns reusable validation rules for name fields (3-100 chars)
// Usage: validation.Field(&user.Name, NameRule()...)
func NameRule() []validation.Rule {
	return []validation.Rule{
		validation.Required.Error("name is required"),
		validation.Length(3, 100).Error("name must be between 3 and 100 characters"),
	}
}

// PasswordRule returns reusable validation rules for password fields (8-100 chars)
// Usage: validation.Field(&user.Password, PasswordRule()...)
func PasswordRule() []validation.Rule {
	return []validation.Rule{
		validation.Required.Error("password is required"),
		validation.Length(8, 100).Error("password must be between 8 and 100 characters"),
	}
}

// GenderRule returns reusable validation rules for gender fields
// Usage: validation.Field(&user.Gender, GenderRule()...)
func GenderRule() []validation.Rule {
	return []validation.Rule{
		validation.In("male", "female", "other").Error("gender must be one of: male, female, other"),
	}
}

// PhoneRule returns reusable validation rules for phone numbers
// Usage: validation.Field(&user.Phone, PhoneRule()...)
func PhoneRule() []validation.Rule {
	return []validation.Rule{
		validation.Required.Error("phone is required"),
		validation.Match(phoneRegex).Error("phone must be a valid phone number"),
	}
}

// URLRule returns reusable validation rules for URL fields
// Usage: validation.Field(&user.Website, URLRule()...)
func URLRule() []validation.Rule {
	return []validation.Rule{
		validation.Required.Error("url is required"),
		is.URL.Error("url must be a valid URL"),
	}
}

// URLRuleOptional returns validation rules for optional URL fields
// Usage: validation.Field(&user.Website, URLRuleOptional()...)
func URLRuleOptional() []validation.Rule {
	return []validation.Rule{
		validation.By(func(value interface{}) error {
			if str, ok := value.(string); ok {
				if str != "" {
					return validation.Validate(str, is.URL.Error("url must be a valid URL"))
				}
			}
			return nil
		}),
	}
}

// AgeRule returns reusable validation rules for age fields (0-150)
// Usage: validation.Field(&user.Age, AgeRule()...)
func AgeRule() []validation.Rule {
	return []validation.Rule{
		validation.Required.Error("age is required"),
		validation.Min(0).Error("age must be at least 0"),
		validation.Max(150).Error("age must be at most 150"),
	}
}

// ============================================================================
// CUSTOM VALIDATION HELPERS
// ============================================================================

// ConfirmPasswordRule creates a validation rule that checks if confirm password matches password
// Usage: validation.Field(&user.ConfirmPassword, append(PasswordRule(), ConfirmPasswordRule(&user.Password))...)
func ConfirmPasswordRule(password *string) validation.Rule {
	return validation.By(func(value interface{}) error {
		if str, ok := value.(string); ok {
			if password == nil || str != *password {
				return validation.NewError("validation_confirm_password_mismatch", "confirm password must match password")
			}
		}
		return nil
	})
}

// MatchFieldRule creates a validation rule that checks if a field matches another field
func MatchFieldRule(fieldValue *string, fieldName string) validation.Rule {
	return validation.By(func(value interface{}) error {
		if str, ok := value.(string); ok {
			if fieldValue == nil || str != *fieldValue {
				return validation.NewError("validation_field_mismatch", "field must match "+fieldName)
			}
		}
		return nil
	})
}

// ============================================================================
// COMPOSITE RULES (Combining multiple rules)
// ============================================================================

// UserEmailRule combines email validation with additional business rules
// Example: validation.Field(&user.Email, UserEmailRule()...)
func UserEmailRule() []validation.Rule {
	rules := EmailRule()
	// Add custom business logic here if needed
	// e.g., check if email domain is allowed
	rules = append(rules, validation.By(func(value interface{}) error {
		// Custom business logic here
		return nil
	}))
	return rules
}

// StrongPasswordRule combines password validation with strength requirements
// Usage: validation.Field(&user.Password, StrongPasswordRule()...)
func StrongPasswordRule() []validation.Rule {
	rules := PasswordRule()
	strengthRule := validation.By(func(value interface{}) error {
		if str, ok := value.(string); ok {
			// Check for at least one uppercase letter
			hasUpper := false
			hasLower := false
			hasDigit := false
			for _, char := range str {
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
			if !hasUpper || !hasLower || !hasDigit {
				return validation.NewError("validation_weak_password", "password must contain at least one uppercase letter, one lowercase letter, and one digit")
			}
		}
		return nil
	})
	rules = append(rules, strengthRule)
	return rules
}

// ============================================================================
// VALIDATION FUNCTIONS (For direct use)
// ============================================================================

// ValidateEmail validates an email string directly
func ValidateEmail(email string) error {
	return validation.Validate(email, EmailRule()...)
}

// ValidateName validates a name string directly
func ValidateName(name string) error {
	return validation.Validate(name, NameRule()...)
}

// ValidatePassword validates a password string directly
func ValidatePassword(password string) error {
	return validation.Validate(password, PasswordRule()...)
}
