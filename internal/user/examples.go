package user

import (
	"github.com/daniel548604106/go-validation/internal/helpers"
	validation "github.com/go-ozzo/ozzo-validation"
)

// ============================================================================
// EXAMPLES: Reusing Validation Rules Across Different Structs
// ============================================================================

// Example 1: Contact struct reusing email validation
type Contact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// Validate uses the same EmailRule() helper as User - consistent validation!
func (c *Contact) Validate() error {
	return validation.ValidateStruct(c,
		validation.Field(&c.Name, helpers.NameRule()...),        // Reused!
		validation.Field(&c.Email, helpers.EmailRule()...),     // Reused! Same as User
		validation.Field(&c.Phone, helpers.PhoneRule()...),      // Reused!
	)
}

// Example 2: Admin struct reusing email and password validation
type Admin struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// Validate reuses the same validation rules - no duplication!
func (a *Admin) Validate() error {
	return validation.ValidateStruct(a,
		validation.Field(&a.Name, helpers.NameRule()...),        // Reused!
		validation.Field(&a.Email, helpers.EmailRule()...),     // Reused! Same as User
		validation.Field(&a.Password, helpers.StrongPasswordRule()...), // Using strong password
		validation.Field(&a.Role, validation.Required, validation.In("admin", "superadmin")),
	)
}

// Example 3: Profile struct with optional email
type Profile struct {
	DisplayName string `json:"display_name"`
	Email       string `json:"email"` // Optional email
	Website     string `json:"website"`
	Bio         string `json:"bio"`
}

// Validate shows how to use optional validation rules
func (p *Profile) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.DisplayName, helpers.NameRule()...),
		validation.Field(&p.Email, helpers.EmailRuleOptional()...), // Optional email
		validation.Field(&p.Website, helpers.URLRuleOptional()...), // Optional URL
		validation.Field(&p.Bio, validation.Length(0, 500).Error("bio must be at most 500 characters")),
	)
}

// Example 4: Company struct reusing multiple validations
type Company struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Website     string `json:"website"`
	Description string `json:"description"`
}

// Validate demonstrates reusing multiple validation rules
func (c *Company) Validate() error {
	return validation.ValidateStruct(c,
		validation.Field(&c.Name, helpers.NameRule()...),    // Reused!
		validation.Field(&c.Email, helpers.EmailRule()...), // Reused!
		validation.Field(&c.Phone, helpers.PhoneRule()...),  // Reused!
		validation.Field(&c.Website, helpers.URLRule()...), // Reused!
		validation.Field(&c.Description, validation.Length(0, 1000)),
	)
}

// ============================================================================
// BENEFITS OF REUSABLE VALIDATION RULES:
// ============================================================================
//
// 1. Consistency: Same validation logic and error messages everywhere
// 2. DRY Principle: Write once, use everywhere
// 3. Maintainability: Change validation in one place, affects all structs
// 4. Testability: Test validation rules once, they work everywhere
// 5. Type Safety: Compile-time checking with ozzo-validation
//
// Example: If you need to change email validation from "required" to "optional"
// across all structs, just update helpers.EmailRule() and all structs using it
// will automatically get the update!
//
// ============================================================================

