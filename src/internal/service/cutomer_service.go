package service

import (
	"customer-service/src/internal/dto"
	"customer-service/src/internal/entity"
	"customer-service/src/internal/repository"
	"customer-service/src/internal/security"
	"customer-service/src/pkg/response"
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type CustomerService interface {
	Register(req *dto.RegisterCustomerRequest) (*dto.CustomerResponse, error)
	Login(req *dto.LoginCustomerRequest) (*dto.LoginResponse, error)
	GetProfile(customerID string) (*dto.CustomerResponse, error)
	UpdateProfile(customerID string, req *dto.UpdateCustomerRequest) (*dto.CustomerResponse, error)
	DeleteCustomer(customerID string) error
	GetAllCustomers(limit, offset int) ([]dto.CustomerResponse, error)
}

type customerService struct {
	validation         *validator.Validate
	logger             *logrus.Logger
	customerRepository repository.CustomerRepository
}

func NewCustomerService(validation *validator.Validate, logger *logrus.Logger, customerRepository repository.CustomerRepository) CustomerService {
	return &customerService{
		validation:         validation,
		logger:             logger,
		customerRepository: customerRepository,
	}
}

// Register creates a new customer with transaction
func (s *customerService) Register(req *dto.RegisterCustomerRequest) (*dto.CustomerResponse, error) {
	// Validate request
	if err := s.validation.Struct(req); err != nil {
		s.logger.WithError(err).Error("Validation failed for register customer")
		return nil, err
	}

	// Check if email already exists
	existingCustomer, err := s.customerRepository.GetByEmail(req.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		s.logger.WithError(err).Error("Failed to check existing email")
		return nil, response.NewErrorResponse(500, "Internal server error")
	}
	if existingCustomer != nil {
		return nil, response.NewErrorResponse(409, "Email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		s.logger.WithError(err).Error("Failed to hash password")
		return nil, response.NewErrorResponse(500, "Internal server error")
	}

	// Create customer entity
	customer := &entity.Customer{
		ID:       uuid.New().String(),
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: string(hashedPassword),
	}

	// Create customer
	if err := s.customerRepository.Create(customer); err != nil {
		s.logger.WithError(err).Error("Failed to create customer")
		return nil, response.NewErrorResponse(500, "Internal server error")
	}

	s.logger.WithField("customer_id", customer.ID).Info("Customer registered successfully")

	return &dto.CustomerResponse{
		ID:        customer.ID,
		Name:      customer.Name,
		Email:     customer.Email,
		Phone:     customer.Phone,
		CreatedAt: customer.CreatedAt,
	}, nil
}

// Login authenticates customer
func (s *customerService) Login(req *dto.LoginCustomerRequest) (*dto.LoginResponse, error) {
	// Validate request
	if err := s.validation.Struct(req); err != nil {
		s.logger.WithError(err).Error("Validation failed for login customer")
		return nil, err
	}

	// Get customer by email
	customer, err := s.customerRepository.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NewErrorResponse(401, "Invalid credentials")
		}
		s.logger.WithError(err).Error("Failed to get customer by email")
		return nil, response.NewErrorResponse(500, "Internal server error")
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(req.Password)); err != nil {
		return nil, response.NewErrorResponse(401, "Invalid credentials")
	}

	// Generate JWT token (implement this based on your JWT package)
	token, err := security.GenerateToken(customer.ID, "customer")
	if err != nil {
		s.logger.WithError(err).Error("Failed to generate token")
		return nil, response.NewErrorResponse(500, "Internal server error")
	}

	s.logger.WithField("customer_id", customer.ID).Info("Customer logged in successfully")

	return &dto.LoginResponse{
		Token: token,
		Customer: dto.CustomerResponse{
			ID:        customer.ID,
			Name:      customer.Name,
			Email:     customer.Email,
			Phone:     customer.Phone,
			CreatedAt: customer.CreatedAt,
		},
	}, nil
}

// GetProfile retrieves customer profile
func (s *customerService) GetProfile(customerID string) (*dto.CustomerResponse, error) {
	customer, err := s.customerRepository.GetByID(customerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NewErrorResponse(404, "Customer not found")
		}
		s.logger.WithError(err).Error("Failed to get customer profile")
		return nil, response.NewErrorResponse(500, "Internal server error")
	}

	return &dto.CustomerResponse{
		ID:        customer.ID,
		Name:      customer.Name,
		Email:     customer.Email,
		Phone:     customer.Phone,
		CreatedAt: customer.CreatedAt,
	}, nil
}

// UpdateProfile updates customer profile with transaction
func (s *customerService) UpdateProfile(customerID string, req *dto.UpdateCustomerRequest) (*dto.CustomerResponse, error) {
	// Validate request
	if err := s.validation.Struct(req); err != nil {
		s.logger.WithError(err).Error("Validation failed for update customer")
		return nil, err
	}

	// Get existing customer
	customer, err := s.customerRepository.GetByID(customerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NewErrorResponse(404, "Customer not found")
		}
		s.logger.WithError(err).Error("Failed to get customer for update")
		return nil, response.NewErrorResponse(500, "Internal server error")
	}

	// Update fields if provided
	if req.Name != "" {
		customer.Name = req.Name
	}
	if req.Phone != "" {
		customer.Phone = req.Phone
	}
	customer.UpdatedAt = time.Now()

	// Update customer with transaction
	if err := s.customerRepository.Update(customer); err != nil {
		s.logger.WithError(err).Error("Failed to update customer")
		return nil, response.NewErrorResponse(500, "Internal server error")
	}

	s.logger.WithField("customer_id", customerID).Info("Customer profile updated successfully")

	return &dto.CustomerResponse{
		ID:        customer.ID,
		Name:      customer.Name,
		Email:     customer.Email,
		Phone:     customer.Phone,
		CreatedAt: customer.CreatedAt,
	}, nil
}

// DeleteCustomer soft deletes customer with transaction
func (s *customerService) DeleteCustomer(customerID string) error {
	// Check if customer exists
	_, err := s.customerRepository.GetByID(customerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.NewErrorResponse(404, "Customer not found")
		}
		s.logger.WithError(err).Error("Failed to get customer for delete")
		return response.NewErrorResponse(500, "Internal server error")
	}

	// Soft delete customer and cascade to addresses
	if err := s.customerRepository.Delete(customerID); err != nil {
		s.logger.WithError(err).Error("Failed to delete customer")
		return response.NewErrorResponse(500, "Internal server error")
	}

	s.logger.WithField("customer_id", customerID).Info("Customer deleted successfully")
	return nil
}

// GetAllCustomers retrieves all customers with pagination
func (s *customerService) GetAllCustomers(limit, offset int) ([]dto.CustomerResponse, error) {
	customers, err := s.customerRepository.GetAll(limit, offset)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get all customers")
		return nil, response.NewErrorResponse(500, "Internal server error")
	}

	var customerResponses []dto.CustomerResponse
	for _, customer := range customers {
		customerResponses = append(customerResponses, dto.CustomerResponse{
			ID:        customer.ID,
			Name:      customer.Name,
			Email:     customer.Email,
			Phone:     customer.Phone,
			CreatedAt: customer.CreatedAt,
		})
	}

	return customerResponses, nil
}
