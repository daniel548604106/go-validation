package user

import (
	"github.com/Oudwins/zog"
	"github.com/daniel548604106/go-validation/internal/helpers"
)

// userSchema defines the validation schema for ZogUser
// zog uses a schema-based approach where you define validation rules separately from the struct
// This provides a clean separation between data model and validation rules
// Now using reusable helper schemas for consistency
var userSchema = zog.Struct(zog.Shape{
	"name":  helpers.ZogNameSchema(),
	"email": helpers.ZogEmailSchema(),
	"gender": helpers.ZogGenderSchema(),
	"password": helpers.ZogPasswordSchema(),
	"confirm_password": helpers.ZogConfirmPasswordSchema(),
})


var postSchema = zog.Struct(zog.Shape{
	"title": zog.String().
		Min(3, zog.Message(helpers.ZogErrors.Post.Title.MinLength)).
		Max(100, zog.Message(helpers.ZogErrors.Post.Title.MaxLength)).
		Required(zog.Message(helpers.ZogErrors.Post.Title.Required)),
	"content": zog.String().
		Min(10, zog.Message(helpers.ZogErrors.Post.Content.MinLength)).
		Max(1000, zog.Message(helpers.ZogErrors.Post.Content.MaxLength)).
		Required(zog.Message(helpers.ZogErrors.Post.Content.Required)),
})

// ZogValidateUser validates a User struct using zog validation
// zog uses schema-based validation where rules are defined separately from the struct
// This approach provides a clean separation between data model and validation rules
// Now using reusable helper functions for consistent error formatting


func (p *ZogPost) ZogValidatePost() error {
return helpers.ValidateZogSchema(postSchema, p)
}
func (u *ZogUser) ZogValidateUser() error {
	// Use helper function to validate, format errors, and add custom validation
	return helpers.ValidateZogSchemaWithCustomValidation(
		userSchema,
		u,
		func() []string {
			// Custom validation for password match
			if u.ConfirmPassword != u.Password {
				return []string{helpers.ZogErrors.ConfirmPassword.MismatchFormatted}
			}
			return nil
		},
	)
}

// ZogValidateUserWithCustomRules demonstrates advanced zog validation features
// Shows how to create reusable validation schemas and custom validators
// Now using helper functions for cleaner code
func (u *ZogUser) ZogValidateUserWithCustomRules() error {
	// Use reusable helper schemas
	schemas := helpers.CreateReusableZogSchemas()

	// Create a custom schema with reusable components
	customUserSchema := zog.Struct(zog.Shape{
		"name":  schemas["name"],
		"email": schemas["email"],
		"password": schemas["password"],
		"confirm_password": schemas["confirm_password"],
		"gender": schemas["gender"],
	})

	// Use helper function for validation and error formatting
	return helpers.ValidateZogSchemaWithCustomValidation(
		customUserSchema,
		u,
		func() []string {
			if u.ConfirmPassword != u.Password {
				return []string{helpers.ZogErrors.ConfirmPassword.MismatchFormatted}
			}
			return nil
		},
	)
}

// CreateReusableZogSchemas is now in helpers package
// This function is kept for backward compatibility but delegates to helpers
// Use helpers.CreateReusableZogSchemas() directly for new code
func CreateReusableZogSchemas() map[string]zog.ZogSchema {
	return helpers.CreateReusableZogSchemas()
}

// ZogValidateUserWithReusableSchemas uses reusable schemas for validation
// This demonstrates the DRY principle - same validation rules can be reused across structs
// Now using helper functions for cleaner, more maintainable code
func (u *ZogUser) ZogValidateUserWithReusableSchemas() error {
	// Use reusable schemas from helpers
	schemas := helpers.CreateReusableZogSchemas()

	// Build schema using reusable components
	reusableSchema := zog.Struct(zog.Shape{
		"name":  schemas["name"],
		"email": schemas["email"],
		"password": schemas["password"],
		"confirm_password": schemas["confirm_password"],
		"gender": schemas["gender"],
	})

	// Use helper function for validation and error formatting
	return helpers.ValidateZogSchemaWithCustomValidation(
		reusableSchema,
		u,
		func() []string {
			if u.ConfirmPassword != u.Password {
				return []string{helpers.ZogErrors.ConfirmPassword.MismatchFormatted}
			}
			return nil
		},
	)
}
