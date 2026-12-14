package middleware

import (
	"starter-service/types"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// ValidateJSON is a generic middleware that parses a JSON body into a typed struct,
// validates it using the validator, and stores it in c.Locals("validatedForm").
// Usage in routes: middleware.ValidateJSON[MyStruct]
func ValidateJSON[T any](c *fiber.Ctx) error {
	form := new(T)

	// Parse JSON body
	if err := c.BodyParser(form); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(types.Response[any]{
			Success: false,
			Message: "Invalid JSON: " + err.Error(),
			Data:    nil,
		})
	}

	// Validate struct
	if err := validate.Struct(form); err != nil {
		errors := make(map[string]string)
		for _, err := range err.(validator.ValidationErrors) {
			errors[err.Field()] = getErrorMessage(err)
		}
		return c.Status(fiber.StatusBadRequest).JSON(types.Response[any]{
			Success: false,
			Message: "Validation failed",
			Data:    errors,
		})
	}

	// Store validated form in context
	c.Locals("validatedForm", form)

	return c.Next()
}
