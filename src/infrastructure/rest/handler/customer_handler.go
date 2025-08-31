package handler

import (
	"customer-service/src/internal/service"
	"customer-service/src/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type CustomerHandler interface{}
type customerHandler struct {
	customerService service.CustomerService
}

func NewCustomerHandler(customerService service.CustomerService) CustomerHandler {
	return &customerHandler{
		customerService: customerService,
	}
}
func (h *customerHandler) Register(c *fiber.Ctx) error {
	return response.Success(c, 201, "OK")
}
