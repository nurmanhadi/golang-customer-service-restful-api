# Customer Service API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
Most endpoints require JWT token in Authorization header:
```
Authorization: Bearer <jwt_token>
```

---

## Customer Endpoints

### 1. Register Customer
**POST** `/customers/register`

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com", 
  "phone": "081234567890",
  "password": "password123"
}
```

**Response (201):**
```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "081234567890",
    "created_at": "2024-12-01T10:00:00Z"
  },
  "path": "/api/v1/customers/register"
}
```

**Error Responses:**
- `400` - Validation error
- `409` - Email already exists

---

### 2. Login Customer
**POST** `/customers/login`

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```

**Response (200):**
```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "customer": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "081234567890",
      "created_at": "2024-12-01T10:00:00Z"
    }
  },
  "path": "/api/v1/customers/login"
}
```

**Error Responses:**
- `400` - Validation error
- `401` - Invalid credentials

---

### 3. Get Customer Profile
**GET** `/customers/profile`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Response (200):**
```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "081234567890",
    "created_at": "2024-12-01T10:00:00Z"
  },
  "path": "/api/v1/customers/profile"
}
```

**Error Responses:**
- `401` - Unauthorized
- `404` - Customer not found

---

### 4. Update Customer Profile
**PUT** `/customers/profile`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Request Body:**
```json
{
  "name": "John Smith",
  "phone": "081234567899"
}
```

**Response (200):**
```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Smith",
    "email": "john@example.com",
    "phone": "081234567899",
    "created_at": "2024-12-01T10:00:00Z"
  },
  "path": "/api/v1/customers/profile"
}
```

**Error Responses:**
- `400` - Validation error
- `401` - Unauthorized
- `404` - Customer not found

---

## Address Endpoints

### 5. Get Customer Addresses
**GET** `/customers/addresses`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Response (200):**
```json
{
  "data": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440000",
      "label": "Home",
      "street": "Jl. Sudirman No. 123",
      "city": "Jakarta",
      "province": "DKI Jakarta",
      "postal_code": "12345",
      "is_default": true,
      "created_at": "2024-12-01T10:00:00Z"
    },
    {
      "id": "770e8400-e29b-41d4-a716-446655440000",
      "label": "Office",
      "street": "Jl. Thamrin No. 456",
      "city": "Jakarta",
      "province": "DKI Jakarta", 
      "postal_code": "12346",
      "is_default": false,
      "created_at": "2024-12-01T11:00:00Z"
    }
  ],
  "path": "/api/v1/customers/addresses"
}
```

**Error Responses:**
- `401` - Unauthorized

---

### 6. Create New Address
**POST** `/customers/addresses`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Request Body:**
```json
{
  "label": "Home",
  "street": "Jl. Sudirman No. 123",
  "city": "Jakarta",
  "province": "DKI Jakarta",
  "postal_code": "12345",
  "is_default": true
}
```

**Response (201):**
```json
{
  "data": {
    "id": "660e8400-e29b-41d4-a716-446655440000",
    "label": "Home",
    "street": "Jl. Sudirman No. 123",
    "city": "Jakarta",
    "province": "DKI Jakarta",
    "postal_code": "12345",
    "is_default": true,
    "created_at": "2024-12-01T10:00:00Z"
  },
  "path": "/api/v1/customers/addresses"
}
```

**Error Responses:**
- `400` - Validation error
- `401` - Unauthorized

---

### 7. Update Address
**PUT** `/customers/addresses/:id`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Request Body:**
```json
{
  "label": "Home Updated",
  "street": "Jl. Sudirman No. 124",
  "city": "Jakarta",
  "province": "DKI Jakarta",
  "postal_code": "12347"
}
```

**Response (200):**
```json
{
  "data": {
    "id": "660e8400-e29b-41d4-a716-446655440000",
    "label": "Home Updated", 
    "street": "Jl. Sudirman No. 124",
    "city": "Jakarta",
    "province": "DKI Jakarta",
    "postal_code": "12347",
    "is_default": true,
    "created_at": "2024-12-01T10:00:00Z"
  },
  "path": "/api/v1/customers/addresses/660e8400-e29b-41d4-a716-446655440000"
}
```

**Error Responses:**
- `400` - Validation error
- `401` - Unauthorized
- `404` - Address not found or not owned by customer

---

### 8. Delete Address
**DELETE** `/customers/addresses/:id`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Response (200):**
```json
{
  "data": {
    "message": "Address deleted successfully"
  },
  "path": "/api/v1/customers/addresses/660e8400-e29b-41d4-a716-446655440000"
}
```

**Error Responses:**
- `401` - Unauthorized
- `404` - Address not found or not owned by customer
- `400` - Cannot delete default address (set another as default first)

---

### 9. Set Default Address
**PUT** `/customers/addresses/:id/default`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Response (200):**
```json
{
  "data": {
    "id": "660e8400-e29b-41d4-a716-446655440000",
    "label": "Home",
    "street": "Jl. Sudirman No. 123",
    "city": "Jakarta", 
    "province": "DKI Jakarta",
    "postal_code": "12345",
    "is_default": true,
    "created_at": "2024-12-01T10:00:00Z"
  },
  "path": "/api/v1/customers/addresses/660e8400-e29b-41d4-a716-446655440000/default"
}
```

**Error Responses:**
- `401` - Unauthorized
- `404` - Address not found or not owned by customer

---

## Health Check

### 10. Health Check
**GET** `/health`

**Response (200):**
```json
{
  "data": {
    "status": "ok",
    "service": "customer-service",
    "timestamp": "2024-12-01T10:00:00Z"
  },
  "path": "/health"
}
```

---

## Error Response Format

All error responses follow this format:

```json
{
  "error": "Error message",
  "path": "/api/v1/customers/register"
}
```

### Validation Error Format:
```json
{
  "error": "Validation failed", 
  "message": "Please check the following fields",
  "details": {
    "Name": "Nama wajib diisi",
    "Email": "Email harus berupa alamat email yang valid"
  },
  "path": "/api/v1/customers/register"
}
```

---

## Business Rules

### Customer:
- Email must be unique
- Password minimum 6 characters
- Phone number 10-15 digits
- Soft delete (data not actually deleted)

### Address:
- Customer can have multiple addresses
- Only one address can be default per customer
- Cannot delete default address (must set another as default first)
- Address belongs to customer (can only manage own addresses)

---

## Status Codes

- `200` - Success
- `201` - Created
- `400` - Bad Request (validation error)
- `401` - Unauthorized
- `404` - Not Found
- `409` - Conflict (duplicate email)
- `500` - Internal Server Error