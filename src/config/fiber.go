package config

import (
	"customer-service/src/pkg/env"
	"customer-service/src/pkg/response"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/goccy/go-json"

	"github.com/gofiber/fiber/v2"
)

func NewFiber() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      env.App.Name,
		Prefork:      env.App.Prefork,
		JSONEncoder:  json.Marshal,
		JSONDecoder:  json.Unmarshal,
		ErrorHandler: errorHandler,
	})
	return app
}
func errorHandler(c *fiber.Ctx, err error) error {
	if validationErr, ok := err.(validator.ValidationErrors); ok {
		var values []string
		for _, fieldErr := range validationErr {
			value := fmt.Sprintf("field %s is %s %s", fieldErr.Field(), fieldErr.Tag(), fieldErr.Param())
			values = append(values, value)
		}
		return c.Status(400).JSON(fiber.Map{
			"error": values,
			"path":  c.OriginalURL(),
		})
	}
	if customErr, ok := err.(*response.ErrorResponse); ok {
		return c.Status(customErr.Code).JSON(fiber.Map{
			"error": customErr.Message,
			"path":  c.OriginalURL(),
		})
	}
	return c.Status(500).JSON(fiber.Map{
		"error": "internal server error",
		"path":  c.OriginalURL(),
	})
}
