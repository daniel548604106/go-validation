# Go Validation Libraries Comparison

This repository demonstrates two popular Go validation libraries with complete, production-ready examples:

1. **go-playground/validator** - Declarative validation using struct tags
2. **ozzo-validation** - Programmatic validation using code

## Quick Start

```bash
# Run the server
go run main.go

# Test go-playground validation
curl -X POST http://localhost:8080/user/go-playground \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "secret123",
    "confirm_password": "secret123",
    "gender": "male"
  }'

# Test ozzo-validation
curl -X POST http://localhost:8080/user/ozzo \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "secret123",
    "confirm_password": "secret123",
    "gender": "male"
  }'
```

## Project Structure

```
.
├── main.go                              # HTTP server with both endpoints
├── internal/
│   ├── user/
│   │   ├── request.go                   # User struct with validation tags
│   │   ├── go-playground-validation.go  # go-playground implementation
│   │   ├── ozzo-validation.go          # ozzo-validation implementation
│   │   └── handler.go                   # HTTP handlers for both approaches
│   └── helpers/
│       └── validation.go                # Helper validation functions
├── VALIDATION_COMPARISON.md             # Detailed comparison document
└── README.md                            # This file
```

## Endpoints

- `GET /` - Health check
- `POST /user` - Uses go-playground validation (default)
- `POST /user/go-playground` - Explicit go-playground validation
- `POST /user/ozzo` - ozzo-validation

## Key Differences

### go-playground/validator

- ✅ Uses struct tags: `validate:"required,email"`
- ✅ Very concise
- ✅ Rules co-located with struct
- ❌ Less type-safe (tags are strings)
- ❌ Requires custom error formatting

### ozzo-validation

- ✅ Uses programmatic code: `validation.Field(&u.Email, validation.Required, is.Email)`
- ✅ Type-safe and IDE-friendly
- ✅ Better error message control
- ✅ More flexible for complex validation
- ❌ More verbose

## See Also

For a detailed comparison, see [VALIDATION_COMPARISON.md](./VALIDATION_COMPARISON.md)

## Dependencies

- `github.com/go-playground/validator/v10` - Struct tag validation
- `github.com/go-ozzo/ozzo-validation/v4` - Programmatic validation
