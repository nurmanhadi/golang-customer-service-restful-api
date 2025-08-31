package repository

import (
	"customer-service/src/internal/entity"

	"gorm.io/gorm"
)

type CustomerRepository interface {
	Create(customer *entity.Customer) error
	GetByID(id string) (*entity.Customer, error)
	GetByEmail(email string) (*entity.Customer, error)
	Update(customer *entity.Customer) error
	Delete(id string) error
	GetAll(limit, offset int) ([]entity.Customer, error)
	Count() (int64, error)
}

type customerRepository struct {
	db *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) CustomerRepository {
	return &customerRepository{
		db: db,
	}
}

// Create creates a new customer
func (r *customerRepository) Create(customer *entity.Customer) error {
	return r.db.Create(customer).Error
}

// GetByID retrieves customer by ID
func (r *customerRepository) GetByID(id string) (*entity.Customer, error) {
	var customer entity.Customer
	err := r.db.Where("id = ?", id).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// GetByEmail retrieves customer by email
func (r *customerRepository) GetByEmail(email string) (*entity.Customer, error) {
	var customer entity.Customer
	err := r.db.Where("email = ?", email).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// Update updates customer data
func (r *customerRepository) Update(customer *entity.Customer) error {
	return r.db.Save(customer).Error
}

// Delete soft deletes customer
func (r *customerRepository) Delete(id string) error {
	return r.db.Delete(&entity.Customer{}, "id = ?", id).Error
}

// GetAll retrieves customers with pagination
func (r *customerRepository) GetAll(limit, offset int) ([]entity.Customer, error) {
	var customers []entity.Customer
	err := r.db.Limit(limit).Offset(offset).Find(&customers).Error
	return customers, err
}

// Count returns total number of customers
func (r *customerRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&entity.Customer{}).Count(&count).Error
	return count, err
}
