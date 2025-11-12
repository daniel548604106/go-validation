# Validation Libraries Comparison: go-playground/validator vs ozzo-validation

This document provides a comprehensive comparison between two popular Go validation libraries to help you decide which one to use for your project.

## Overview

### go-playground/validator (v10)

- **Approach**: Declarative validation using struct tags
- **Philosophy**: "Convention over configuration" - define validation rules in struct tags
- **GitHub**: https://github.com/go-playground/validator

### ozzo-validation

- **Approach**: Programmatic validation using code
- **Philosophy**: "Explicit is better than implicit" - define validation rules in code
- **GitHub**: https://github.com/go-ozzo/ozzo-validation

---

## Syntax Comparison

### Example: Validating a User Struct

#### go-playground/validator (Struct Tags)

```go
type User struct {
    Name           string `json:"name" validate:"required,min=3,max=100"`
    Gender         string `json:"gender" validate:"omitempty,oneof=male female other"`
    Email          string `json:"email" validate:"required,email"`
    Password       string `json:"password" validate:"required,min=8,max=100"`
    ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
}

// Usage
func ValidateUser(user *User) error {
    return validate.Struct(user)
}
```

**Key Points:**

- Validation rules are defined in struct tags
- Very concise and readable
- Rules are co-located with the struct definition
- Uses reflection to validate

#### ozzo-validation (Programmatic)

```go
type User struct {
    Name           string `json:"name"`
    Gender         string `json:"gender"`
    Email          string `json:"email"`
    Password       string `json:"password"`
    ConfirmPassword string `json:"confirm_password"`
}

// Usage
func (u *User) OzzoValidateUser() error {
    return validation.ValidateStruct(u,
        validation.Field(&u.Name,
            validation.Required.Error("name is required"),
            validation.Length(3, 100).Error("name must be between 3 and 100 characters"),
        ),
        validation.Field(&u.Email,
            validation.Required.Error("email is required"),
            is.Email.Error("email must be a valid email address"),
        ),
        validation.Field(&u.Gender,
            validation.In("male", "female", "other").Error("gender must be one of: male, female, other"),
        ),
        validation.Field(&u.Password,
            validation.Required.Error("password is required"),
            validation.Length(8, 100).Error("password must be between 8 and 100 characters"),
        ),
        validation.Field(&u.ConfirmPassword,
            validation.Required.Error("confirm password is required"),
            validation.Length(8, 100).Error("confirm password must be between 8 and 100 characters"),
            validation.By(func(value interface{}) error {
                if str, ok := value.(string); ok && str != u.Password {
                    return errors.New("confirm password must match password")
                }
                return nil
            }),
        ),
    )
}
```

**Key Points:**

- Validation rules are defined in code
- More verbose but more explicit
- Rules are separated from struct definition
- Type-safe and IDE-friendly

---

## Detailed Comparison

### 1. **Code Location & Organization**

| Aspect                     | go-playground/validator     | ozzo-validation                 |
| -------------------------- | --------------------------- | ------------------------------- |
| **Where rules live**       | Struct tags (co-located)    | Separate validation functions   |
| **Separation of concerns** | Rules mixed with data model | Rules separated from data model |
| **Readability**            | Very concise                | More verbose but explicit       |

**go-playground Example:**

```go
type User struct {
    Email string `validate:"required,email"`  // Rule is here
}
```

**ozzo Example:**

```go
type User struct {
    Email string  // No rules here
}

func (u *User) Validate() error {
    return validation.ValidateStruct(u,
        validation.Field(&u.Email, validation.Required, is.Email),  // Rule is here
    )
}
```

### 2. **Type Safety & IDE Support**

| Aspect                    | go-playground/validator    | ozzo-validation        |
| ------------------------- | -------------------------- | ---------------------- |
| **Compile-time checking** | Limited (tags are strings) | Full (code is checked) |
| **IDE autocomplete**      | Limited for tags           | Full support           |
| **Refactoring**           | Manual tag updates needed  | IDE can refactor       |
| **Type errors**           | Runtime only               | Compile-time           |

**go-playground:**

- Tags are strings, so typos won't be caught until runtime
- Example: `validate:"requird"` (typo) won't be caught until validation runs

**ozzo:**

- Code is checked at compile time
- Example: `validation.Requird` would cause a compile error

### 3. **Custom Validation**

#### go-playground/validator

```go
// Register custom validator
validate.RegisterValidation("password_match", func(fl validator.FieldLevel) bool {
    confirmPassword := fl.Field().String()
    parent := fl.Parent()
    if parent.Kind() == reflect.Ptr {
        parent = parent.Elem()
    }
    passwordField := parent.FieldByName("Password")
    return confirmPassword == passwordField.String()
})

// Use in struct tag
type User struct {
    ConfirmPassword string `validate:"required,password_match"`
}
```

#### ozzo-validation

```go
// Inline custom validation
validation.Field(&u.ConfirmPassword,
    validation.Required,
    validation.By(func(value interface{}) error {
        if str, ok := value.(string); ok && str != u.Password {
            return errors.New("confirm password must match password")
        }
        return nil
    }),
)

// Or create reusable rules
passwordMatchRule := validation.By(func(value interface{}) error {
    // ... validation logic
})
```

**Comparison:**

- **go-playground**: Requires registration, uses reflection, less readable
- **ozzo**: Inline or reusable, more readable, type-safe

### 4. **Error Messages**

#### go-playground/validator

```go
// Default error format
err := validate.Struct(user)
// Error: "Key: 'User.Email' Error:Field validation for 'Email' failed on the 'email' tag"

// Custom error formatting required
func formatValidationError(err validator.FieldError) string {
    switch err.Tag() {
    case "required":
        return fmt.Sprintf("%s is required", err.Field())
    // ...
    }
}
```

#### ozzo-validation

```go
// Built-in custom error messages
validation.Field(&u.Email,
    validation.Required.Error("email is required"),
    is.Email.Error("email must be a valid email address"),
)

// Or use default messages
validation.Field(&u.Email, validation.Required, is.Email)
```

**Comparison:**

- **go-playground**: Requires custom error formatting
- **ozzo**: Built-in support for custom error messages per rule

### 5. **Conditional Validation**

#### go-playground/validator

```go
// Use omitempty for optional fields
type User struct {
    Gender string `validate:"omitempty,oneof=male female other"`
}

// Complex conditions require custom validators
validate.RegisterValidation("required_if", func(fl validator.FieldLevel) bool {
    // Complex logic here
})
```

#### ozzo-validation

```go
// Easy conditional validation
validation.Field(&u.Gender,
    validation.When(u.Gender != "", validation.In("male", "female", "other")),
)

// Or skip validation entirely
if u.Gender != "" {
    validation.Field(&u.Gender, validation.In("male", "female", "other"))
}
```

**Comparison:**

- **go-playground**: Limited conditional support, requires custom validators
- **ozzo**: More flexible with `validation.When()` and programmatic control

### 6. **Performance**

| Aspect               | go-playground/validator       | ozzo-validation           |
| -------------------- | ----------------------------- | ------------------------- |
| **Reflection usage** | Heavy (reads struct tags)     | Moderate (field pointers) |
| **Compilation**      | Rules parsed at runtime       | Rules compiled            |
| **Speed**            | Slightly slower (tag parsing) | Slightly faster           |
| **Memory**           | More allocations              | Fewer allocations         |

**Note:** Performance difference is usually negligible for most applications.

### 7. **Learning Curve**

| Aspect                | go-playground/validator   | ozzo-validation                  |
| --------------------- | ------------------------- | -------------------------------- |
| **Initial setup**     | Simple (just add tags)    | Requires writing validation code |
| **Tag syntax**        | Need to learn tag format  | Standard Go code                 |
| **Custom validators** | More complex (reflection) | More intuitive (functions)       |
| **Documentation**     | Extensive tag reference   | Standard Go patterns             |

### 8. **Community & Ecosystem**

| Aspect            | go-playground/validator   | ozzo-validation     |
| ----------------- | ------------------------- | ------------------- |
| **Popularity**    | Very popular (most stars) | Popular but less so |
| **Ecosystem**     | Many integrations         | Good integrations   |
| **Maintenance**   | Active                    | Active              |
| **Gin framework** | Built-in support          | Manual integration  |

---

## When to Use Which?

### Use go-playground/validator when:

✅ **You prefer declarative style**

- Want validation rules co-located with structs
- Like the "convention over configuration" approach

✅ **Simple validation needs**

- Standard validations (required, email, length, etc.)
- Don't need complex conditional logic

✅ **Using Gin framework**

- Gin has built-in support for go-playground/validator

✅ **Quick prototyping**

- Faster to add tags than write validation functions

✅ **Team prefers tags**

- Team is comfortable with struct tags

### Use ozzo-validation when:

✅ **You prefer explicit code**

- Want validation rules in code, not tags
- Prefer "explicit is better than implicit"

✅ **Complex validation logic**

- Need conditional validation
- Complex business rules
- Cross-field validation

✅ **Type safety is important**

- Want compile-time checking
- Better IDE support

✅ **Reusable validation rules**

- Need to share validation logic across structs
- Want to compose validation rules

✅ **Better error messages**

- Need fine-grained error message control
- Want different messages for different contexts

✅ **Testing validation logic**

- Easier to unit test validation functions
- Can test validation rules independently

---

## Code Examples in This Repository

### Files:

1. **`internal/user/request.go`**

   - User struct with go-playground validation tags

2. **`internal/user/go-playground-validation.go`**

   - Complete go-playground validation implementation
   - Custom error formatting
   - Custom validator example

3. **`internal/user/ozzo-validation.go`**

   - Complete ozzo-validation implementation
   - Custom validation rules
   - Reusable rule examples

4. **`internal/user/handler.go`**
   - Two handler functions demonstrating both approaches:
     - `HandleUserWithGoPlayground()` - uses struct tags
     - `HandleUserWithOzzo()` - uses programmatic rules

### Testing Both Approaches:

```bash
# Test go-playground validation
curl -X POST http://localhost:8080/user \
  -H "Content-Type: application/json" \
  -d '{"name":"John","email":"john@example.com","password":"secret123","confirm_password":"secret123"}'

# Test ozzo validation (if you add a separate endpoint)
curl -X POST http://localhost:8080/user-ozzo \
  -H "Content-Type: application/json" \
  -d '{"name":"John","email":"john@example.com","password":"secret123","confirm_password":"secret123"}'
```

---

## Summary Table

| Feature               | go-playground/validator | ozzo-validation  | Winner           |
| --------------------- | ----------------------- | ---------------- | ---------------- |
| **Syntax**            | Struct tags             | Code             | Tie (preference) |
| **Conciseness**       | Very concise            | More verbose     | go-playground    |
| **Type Safety**       | Runtime                 | Compile-time     | ozzo             |
| **IDE Support**       | Limited                 | Full             | ozzo             |
| **Custom Validation** | Complex                 | Simple           | ozzo             |
| **Error Messages**    | Manual formatting       | Built-in         | ozzo             |
| **Conditional Logic** | Limited                 | Flexible         | ozzo             |
| **Performance**       | Slightly slower         | Slightly faster  | ozzo             |
| **Learning Curve**    | Easy tags               | Standard Go      | Tie              |
| **Ecosystem**         | Very popular            | Popular          | go-playground    |
| **Maintainability**   | Tags can get messy      | Clean separation | ozzo             |

---

## Recommendation

**For most projects:** Start with **go-playground/validator** if you want quick, simple validation with minimal code.

**For complex projects:** Use **ozzo-validation** if you need:

- Complex validation logic
- Better type safety
- More control over error messages
- Easier testing of validation rules

**Hybrid approach:** You can use both! Use go-playground for simple structs and ozzo for complex validation scenarios.

---

## Additional Resources

- [go-playground/validator Documentation](https://pkg.go.dev/github.com/go-playground/validator/v10)
- [ozzo-validation Documentation](https://github.com/go-ozzo/ozzo-validation)
- [go-playground/validator Examples](https://github.com/go-playground/validator/tree/master/_examples)
- [ozzo-validation Examples](https://github.com/go-ozzo/ozzo-validation/tree/master/examples)
