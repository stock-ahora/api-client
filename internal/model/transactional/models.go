package models

import (
	"time"

	"github.com/google/uuid"
)

// ClientAccount represents a record in the client_account table.
type ClientAccount struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	Name      string     `gorm:"column:name;not null"`
	CreatedAt time.Time  `gorm:"column:created_at;not null"`
	UpdatedAt *time.Time `gorm:"column:updated_ad"`

	// Relationships
	Users    []UserAccount `gorm:"foreignKey:ClientAccountID"`
	Products []Product     `gorm:"foreignKey:ClientAccountID"`
	Requests []Request     `gorm:"foreignKey:ClientAccountID"`
}

// TableName overrides the default table name.
func (ClientAccount) TableName() string {
	return "client_account"
}

// UserAccount represents a record in the user_account table.
type UserAccount struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey"`
	Name            string         `gorm:"column:name;not null"`
	Surname         *string        `gorm:"column:surname"`
	Email           string         `gorm:"column:email;not null"`
	ClientAccountID *uuid.UUID     `gorm:"column:client_account_id;type:uuid"`
	ClientAccount   *ClientAccount `gorm:"foreignKey:ClientAccountID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	Admin           bool           `gorm:"column:admin;not null"`
	CreatedAt       time.Time      `gorm:"column:created_at;not null"`
	UpdatedAt       *time.Time     `gorm:"column:updated_ad"`
}

// TableName overrides the default table name.
func (UserAccount) TableName() string {
	return "user_account"
}

// Product represents a record in the product table.
type Product struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey"`
	ReferencialID   uuid.UUID      `gorm:"column:referencial_id;type:uuid;not null"`
	Name            string         `gorm:"column:name;not null"`
	Description     string         `gorm:"column:description;not null"`
	Stock           int            `gorm:"column:stock;not null"`
	Status          *string        `gorm:"column:status"`
	ClientAccountID *uuid.UUID     `gorm:"column:client_account_id;type:uuid"`
	ClientAccount   *ClientAccount `gorm:"foreignKey:ClientAccountID;references:ID"`
	CreatedAt       *time.Time     `gorm:"column:created_at"`
	UpdatedAt       *time.Time     `gorm:"column:update_at"`

	// Relationships
	SKUs               []SKU               `gorm:"foreignKey:ProductID"`
	Movements          []Movement          `gorm:"foreignKey:ProductID"`
	RequestPerProducts []RequestPerProduct `gorm:"foreignKey:ProductID"`
}

// TableName overrides the default table name.
func (Product) TableName() string {
	return "product"
}

// SKU represents a record in the sku table.
type SKU struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	NameSKU   string     `gorm:"column:name_sku;not null"`
	Status    *bool      `gorm:"column:status"`
	ProductID *uuid.UUID `gorm:"column:product_id;type:uuid"`
	Product   *Product   `gorm:"foreignKey:ProductID;references:ID"`
	CreatedAt *time.Time `gorm:"column:created_at"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
}

// TableName overrides the default table name.
func (SKU) TableName() string {
	return "sku"
}

// MovementsType represents a record in the movements_type table.
type MovementsType struct {
	ID          int     `gorm:"column:id;primaryKey;autoIncrement"`
	Name        *string `gorm:"column:name"`
	Description *string `gorm:"column:description"`

	// Relationships
	Requests  []Request  `gorm:"foreignKey:MovementTypeID"`
	Movements []Movement `gorm:"foreignKey:MovementTypeID"`
}

// TableName overrides the default table name.
func (MovementsType) TableName() string {
	return "movements_type"
}

// Request represents a record in the request table.
type Request struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey"`
	ClientAccountID *uuid.UUID     `gorm:"column:client_account_id;type:uuid"`
	ClientAccount   *ClientAccount `gorm:"foreignKey:ClientAccountID;references:ID"`
	Status          *string        `gorm:"column:status"`
	CreatedAt       *time.Time     `gorm:"column:create_at"`
	UpdatedAt       *time.Time     `gorm:"column:updated_at"`
	MovementTypeID  int            `gorm:"column:movement_type_id;not null"`
	MovementType    MovementsType  `gorm:"foreignKey:MovementTypeID;references:ID"`

	// Relationships
	Movements          []Movement          `gorm:"foreignKey:RequestID"`
	RequestPerProducts []RequestPerProduct `gorm:"foreignKey:RequestID"`
	Documents          []Document          `gorm:"foreignKey:RequestID"`
}

// TableName overrides the default table name.
func (Request) TableName() string {
	return "request"
}

// Movement represents a record in the movement table.
type Movement struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey"`
	Count          *int           `gorm:"column:count"`
	ProductID      *uuid.UUID     `gorm:"column:product_id;type:uuid"`
	Product        *Product       `gorm:"foreignKey:ProductID;references:ID"`
	DateLimit      *time.Time     `gorm:"column:date_limit;type:time"`
	RequestID      *uuid.UUID     `gorm:"column:request_id;type:uuid"`
	Request        *Request       `gorm:"foreignKey:RequestID;references:ID"`
	MovementTypeID *int           `gorm:"column:movement_type_id"`
	MovementType   *MovementsType `gorm:"foreignKey:MovementTypeID;references:ID"`
	CreatedAt      *time.Time     `gorm:"column:create_at"`
	UpdatedAt      *time.Time     `gorm:"column:updated_at"`

	// Relationships
	RequestPerProducts []RequestPerProduct `gorm:"foreignKey:MovementID"`
}

// TableName overrides the default table name.
func (Movement) TableName() string {
	return "movement"
}

// RequestPerProduct represents a record in the request_per_product table.
type RequestPerProduct struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey"`
	ProductID  *uuid.UUID `gorm:"column:product_id;type:uuid"`
	Product    *Product   `gorm:"foreignKey:ProductID;references:ID"`
	MovementID *uuid.UUID `gorm:"column:movement_id;type:uuid"`
	Movement   *Movement  `gorm:"foreignKey:MovementID;references:ID"`
	RequestID  *uuid.UUID `gorm:"column:request_id;type:uuid"`
	Request    *Request   `gorm:"foreignKey:RequestID;references:ID"`
}

// TableName overrides the default table name.
func (RequestPerProduct) TableName() string {
	return "request_per_product"
}

// Document represents a record in the documents table.
type Document struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey"`
	S3Path     *string    `gorm:"column:s3_path"`
	RequestID  *uuid.UUID `gorm:"column:request_id;type:uuid"`
	Request    *Request   `gorm:"foreignKey:RequestID;references:ID"`
	CreatedAt  *time.Time `gorm:"column:created_at"`
	UpdatedAt  *time.Time `gorm:"column:update_at"`
	TextractID *string    `gorm:"column:textract_id"`
}

// TableName overrides the default table name.
func (Document) TableName() string {
	return "documents"
}
