package user

import (
	"github.com/daniel548604106/go-validation/internal/helpers"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// OzzoValidateUser validates a User struct using ozzo-validation
// This uses programmatic validation rules (code-based, not struct tags)
// Now using reusable helper functions for consistent validation across structs
func (u *OzzoUser) OzzoValidateUser() error {
	return validation.ValidateStruct(u,
		// Using reusable helper rules - same validation and error messages everywhere
		// Spread the slice of rules using ... operator
		validation.Field(&u.Name, helpers.NameRule()...),
		validation.Field(&u.Email, helpers.EmailRule()...),
		validation.Field(&u.Gender, helpers.GenderRule()...),
		validation.Field(&u.Password, helpers.PasswordRule()...),
		validation.Field(&u.ConfirmPassword, 
			append(helpers.PasswordRule(), helpers.ConfirmPasswordRule(&u.Password))...,
		),
	)
}

// OzzoValidateUserWithCustomRules demonstrates advanced ozzo-validation features
// This shows how to create reusable validation rules
// Note: This is an alternative approach - the helper functions approach above is recommended
func (u *OzzoUser) OzzoValidateUserWithCustomRules() error {
	// Using helper functions is the recommended approach for consistency
	// This method shows an alternative way to define rules inline
	return validation.ValidateStruct(u,
		validation.Field(&u.Name, helpers.NameRule()...),
		validation.Field(&u.Email, helpers.EmailRule()...),
		validation.Field(&u.Gender, helpers.GenderRule()...),
		validation.Field(&u.Password, helpers.StrongPasswordRule()...), // Using strong password
		validation.Field(&u.ConfirmPassword, 
			append(helpers.PasswordRule(), helpers.ConfirmPasswordRule(&u.Password))...,
		),
	)
}

