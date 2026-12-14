# OpenAPI with swaggo (Go)

Go projects generate OpenAPI 2.0 (Swagger) specs from docstring annotations with
[swaggo/swag](https://github.com/swaggo/swag), served live via `gin-swagger`.

## Contents

- Setup
- Generate the Spec
- main.go: Global Annotations
- routes.go: Register the UI Endpoint
- Handler Annotations
- Reusable Response Structs
- Struct Tags for Schema Generation
- Security Schemes
- Multiple Tags per Handler
- Path Parameters with Gin
- Healthcheck (No Spec Entry Needed)
- Best Practices

## Setup

```bash
# Install swag CLI
go install github.com/swaggo/swag/cmd/swag@v1.16.4

# Add dependencies
go get github.com/swaggo/swag
go get github.com/swaggo/gin-swagger
go get github.com/swaggo/files
```

## Generate the Spec

```bash
# Parse from main.go entry point; follow imported packages
swag init -g cmd/api/main.go --parseDependency --parseInternal
```

Writes `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`; commit them or regenerate in CI.
Makefile target:

```makefile
.PHONY: swagger
swagger: tools
	swag init -g cmd/api/main.go --parseDependency --parseInternal
```

## main.go: Global Annotations

Put global annotations in the `main` comment block; import the generated `docs` package so `swag` finds it:

```go
// Package main is the entry point for the API server.
package main

import (
    docs "github.com/yourorg/yourapp/docs" // required: triggers docs registration
    _ "github.com/swaggo/swag"
)

// @title        My API
// @version      1.0
// @description  Short description of the API.
// @contact.name API Support
// @contact.email support@example.com
// @host         api.example.com
// @BasePath     /v1
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
    docs.SwaggerInfo.Title = "My API" // can also override at runtime
    // ...
}
```

## routes.go: Register the UI Endpoint

```go
import (
    swaggerFiles "github.com/swaggo/files"
    ginSwagger    "github.com/swaggo/gin-swagger"
)

// Serve Swagger UI at /v1/docs/
router.GET("/v1/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
```

## Handler Annotations

Every exported handler in the spec needs a `godoc` comment block (`//` lines with `@` tags) directly
above its signature.

### Complete Example

```go
// CreateUser godoc
// @Summary     Create a new user
// @Description Registers a new user account and returns the created resource.
// @Tags        Users
// @Accept      json
// @Produce     json
// @Param       body body CreateUserRequest true "User payload"
// @Success     201 {object} User
// @Failure     400 {object} ErrorResponse "Invalid request body"
// @Failure     409 {object} ErrorResponse "User already exists"
// @Failure     500 {object} ErrorResponse "Internal server error"
// @Security    BearerAuth
// @Router      /users [post]
func (s *Server) CreateUser(c *gin.Context) { /* ... */ }
```

### Annotation Reference

| Annotation | Format | Example |
|---|---|---|
| `@Summary` | Short title (< 120 chars) | `@Summary List users` |
| `@Description` | Longer explanation (markdown OK) | `@Description Returns paginated list.` |
| `@Tags` | Comma-free group name (one per line) | `@Tags Users` |
| `@Accept`, `@Produce` | MIME type | `@Accept json` |
| `@Param` | `name location type required "desc"` | see below |
| `@Success`, `@Failure` | `code {kind} Type "desc"` | `@Success 200 {object} User`, `@Failure 404 {object} ErrorResponse "not found"` |
| `@Security` | scheme name defined globally | `@Security BearerAuth` |
| `@Router` | `path [method]` | `@Router /users/{id} [get]` |
| `@Deprecated` | (no value) | `@Deprecated` |

### @Param Locations

| Location (keyword) | Example |
|---|---|
| JSON body (`body`) | `@Param body body CreateUserRequest true "payload"` |
| Path segment (`path`) | `@Param id path string true "User ID"` |
| Query string (`query`) | `@Param limit query int false "Page size"` |
| Header (`header`) | `@Param X-Request-ID header string false "Trace ID"` |
| Form field (`formData`) | `@Param file formData file true "Upload"` |

### Response Kinds

`{object}` single struct, `{array}` slice of structs, `{string}` plain string, `{integer}` integer.
Qualify a type from another package: `{object} models.User`.

## Reusable Response Structs

Define shared wrappers once, reuse them across handlers; `example` tags populate spec sample values:

```go
// Response is the standard envelope for API responses.
type Response struct {
    Message string        `json:"message"`
    Values  []interface{} `json:"values,omitempty"`
}

// ErrorResponse is the standard error envelope.
type ErrorResponse struct {
    Error struct {
        Code    string `json:"code" example:"RESOURCE_NOT_FOUND"`
        Message string `json:"message" example:"User 123 not found"`
    } `json:"error"`
}
```

## Struct Tags for Schema Generation

swag builds schema definitions from struct fields:

```go
type CreateUserRequest struct {
    Email    string `json:"email"    binding:"required" example:"user@example.com"`
    Name     string `json:"name"     binding:"required" minLength:"1" maxLength:"100" example:"Jane Doe"`
    Role     string `json:"role"     enums:"admin,editor,viewer" default:"viewer"`
    Age      int    `json:"age,omitempty" minimum:"0" maximum:"120"`
    Tags     []string `json:"tags"   uniqueItems:"true"`
}
```

Extra tags: `example`, `enums`, `default`, `minimum`, `maximum`, `minLength`,
`maxLength`, `format`, `readOnly`.

## Security Schemes

### Bearer JWT (most common)

Global definition: the `@securityDefinitions.apikey BearerAuth` block in main.go above. Per handler:
`// @Security BearerAuth`.

### Basic Auth

```go
// In main.go:
// @Security                  BasicAuth
// @securityDefinitions.basic BasicAuth
```

### OAuth2

```go
// In main.go:
// @securityDefinitions.oauth2.accessCode OAuth2
// @tokenUrl https://auth.example.com/oauth/token
// @authorizationUrl https://auth.example.com/oauth/authorize
// @scope.read:users Read user data
// @scope.write:users Write user data
```

## Multiple Tags per Handler

One `@Tags` line per tag, never comma-separated:

```go
// @Tags entra
// @Tags config
```

## Path Parameters with Gin

`:param` in the Gin route, `{param}` in `@Router`:

```go
// @Router /users/{id} [get]
func (s *Server) GetUser(c *gin.Context) {
    id := c.Param("id")
}
```

## Healthcheck (No Spec Entry Needed)

Typically leave unauthenticated utility routes (healthcheck, metrics, pprof) unannotated: they clutter
the spec. Register them outside the versioned group.

## Best Practices

1. **godoc first**: the handler comment must start with `FuncName godoc` or swag may skip it.
2. **`@Failure`**: document 400, 401, 403, 404, 500 on every protected endpoint.
3. **`@Security`**: required on any route behind JWT middleware.
4. **Concrete types**: `{object} MyResponse` gives a useful schema; `{object} interface{}` does not.
5. **Regenerate after every handler change**: `docs/` is generated output; run `make swagger` in CI.
6. **Validate in CI**: `swagger-cli validate docs/swagger.json` or `spectral lint docs/swagger.yaml`.
7. **Consistent `@Tags`** give a clean, navigable Swagger UI.
