package helpers

import (
	"fmt"
	"strings"

	"github.com/Oudwins/zog"
)

// ============================================================================
// ZOG VALIDATION REUSABLE HELPERS
// ============================================================================

// FormatZogValidationErrors formats zog validation issues into a single error string
// This ensures consistent error formatting across all zog validations
// Usage: if issues := schema.Validate(data); issues != nil { return FormatZogValidationErrors(issues) }
// Note: StructSchema.Validate returns ZogIssueMap, not ZogIssueList
func FormatZogValidationErrors(issues zog.ZogIssueMap) error {
	if issues == nil || len(issues) == 0 {
		return nil
	}

	var errMsgs []string
	for field, fieldIssues := range issues {
		for _, issue := range fieldIssues {
			errMsgs = append(errMsgs, fmt.Sprintf("%s: %s", field, issue.Error()))
		}
	}

	return fmt.Errorf("%s: %s", ZogErrValidationFailed, strings.Join(errMsgs, "; "))
}

// FormatZogValidationErrorsWithCustomErrors formats zog validation issues and appends custom errors
// This is useful when you have additional custom validation beyond the schema
// Usage: return FormatZogValidationErrorsWithCustomErrors(issues, "field: custom error")
func FormatZogValidationErrorsWithCustomErrors(issues zog.ZogIssueMap, customErrors ...string) error {
	var errMsgs []string

	// Add schema validation errors
	if issues != nil && len(issues) > 0 {
		for field, fieldIssues := range issues {
			for _, issue := range fieldIssues {
				errMsgs = append(errMsgs, fmt.Sprintf("%s: %s", field, issue.Error()))
			}
		}
	}

	// Add custom errors
	errMsgs = append(errMsgs, customErrors...)

	if len(errMsgs) == 0 {
		return nil
	}

	return fmt.Errorf("%s: %s", ZogErrValidationFailed, strings.Join(errMsgs, "; "))
}

// ============================================================================
// REUSABLE ZOG SCHEMAS
// ============================================================================

// CreateReusableZogSchemas returns a map of reusable zog validation schemas
// These can be used across different structs to ensure consistency
// Similar to the helpers pattern used in ozzo-validation
func CreateReusableZogSchemas() map[string]zog.ZogSchema {
	return map[string]zog.ZogSchema{
		"email":           ZogEmailSchema(),
		"name":            ZogNameSchema(),
		"password":        ZogPasswordSchema(),
		"confirm_password": ZogConfirmPasswordSchema(),
		"gender":          ZogGenderSchema(),
	}
}

// ZogEmailSchema returns a reusable email validation schema
// Usage: zog.Struct(zog.Shape{"email": ZogEmailSchema()})
func ZogEmailSchema() zog.ZogSchema {
	return zog.String().
		Email(zog.Message(ZogErrEmailInvalid)).
		Required(zog.Message(ZogErrEmailRequired))
}

// ZogEmailSchemaOptional returns an optional email validation schema
func ZogEmailSchemaOptional() zog.ZogSchema {
	return zog.String().
		Email(zog.Message(ZogErrEmailInvalid)).
		Optional()
}

// ZogNameSchema returns a reusable name validation schema (3-100 characters)
func ZogNameSchema() zog.ZogSchema {
	return zog.String().
		Min(3, zog.Message(ZogErrNameMinLength)).
		Max(100, zog.Message(ZogErrNameMaxLength)).
		Required(zog.Message(ZogErrNameRequired))
}

// ZogPasswordSchema returns a reusable password validation schema (8-100 characters)
func ZogPasswordSchema() zog.ZogSchema {
	return zog.String().
		Min(8, zog.Message(ZogErrPasswordMinLength)).
		Max(100, zog.Message(ZogErrPasswordMaxLength)).
		Required(zog.Message(ZogErrPasswordRequired))
}

// ZogConfirmPasswordSchema returns a reusable confirm password validation schema (8-100 characters)
func ZogConfirmPasswordSchema() zog.ZogSchema {
	return zog.String().
		Min(8, zog.Message(ZogErrConfirmPasswordMinLength)).
		Max(100, zog.Message(ZogErrConfirmPasswordMaxLength)).
		Required(zog.Message(ZogErrConfirmPasswordRequired))
}

// ZogGenderSchema returns a reusable gender validation schema
func ZogGenderSchema() zog.ZogSchema {
	return zog.String().
		OneOf([]string{"male", "female", "other"}, zog.Message(ZogErrGenderInvalid))
}

// ZogPhoneSchema returns a reusable phone validation schema
func ZogPhoneSchema() zog.ZogSchema {
	return zog.String().
		Match(phoneRegex, zog.Message(ZogErrPhoneInvalid)).
		Required(zog.Message(ZogErrPhoneRequired))
}

// ZogURLSchema returns a reusable URL validation schema
func ZogURLSchema() zog.ZogSchema {
	return zog.String().
		URL(zog.Message(ZogErrURLInvalid)).
		Required(zog.Message(ZogErrURLRequired))
}

// ZogURLSchemaOptional returns an optional URL validation schema
func ZogURLSchemaOptional() zog.ZogSchema {
	return zog.String().
		URL(zog.Message(ZogErrURLInvalid)).
		Optional()
}

// ============================================================================
// COMPOSITE ZOG SCHEMAS
// ============================================================================

// ZogStrongPasswordSchema returns a password schema with strength requirements
// This combines basic password validation with additional strength checks
func ZogStrongPasswordSchema() zog.ZogSchema {
	return zog.String().
		Min(8, zog.Message(ZogErrPasswordMinLength)).
		Max(100, zog.Message(ZogErrPasswordMaxLength)).
		Required(zog.Message(ZogErrPasswordRequired)).
		ContainsUpper(zog.Message(ZogErrPasswordUpper)).
		ContainsDigit(zog.Message(ZogErrPasswordDigit))
}

// ============================================================================
// VALIDATION HELPER FUNCTIONS
// ============================================================================

// ValidateZogSchema validates data against a zog StructSchema and returns a formatted error
// This is a convenience function that combines validation and error formatting
// Note: This only works with StructSchema, not generic ZogSchema
func ValidateZogSchema(schema *zog.StructSchema, data interface{}) error {
	issues := schema.Validate(data)
	return FormatZogValidationErrors(issues)
}

// ValidateZogSchemaWithCustomValidation validates data and allows custom validation
// Note: This only works with StructSchema, not generic ZogSchema
func ValidateZogSchemaWithCustomValidation(
	schema *zog.StructSchema,
	data interface{},
	customValidator func() []string,
) error {
	issues := schema.Validate(data)
	customErrors := customValidator()
	return FormatZogValidationErrorsWithCustomErrors(issues, customErrors...)
}

