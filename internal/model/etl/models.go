package etl

import (
	"time"

	"github.com/google/uuid"
)

// DimFecha represents the dim_fecha table.
type DimFecha struct {
	FechaKey  int       `gorm:"column:fecha_key;primaryKey"`
	Fecha     time.Time `gorm:"column:fecha;type:date;not null"`
	Dia       int       `gorm:"column:dia;not null"`
	Mes       int       `gorm:"column:mes;not null"`
	Anio      int       `gorm:"column:anio;not null"`
	Trimestre int       `gorm:"column:trimestre;not null"`
	DiaSemana int       `gorm:"column:dia_semana;not null"`
	NombreDia string    `gorm:"column:nombre_dia;size:20;not null"`
	NombreMes string    `gorm:"column:nombre_mes;size:20;not null"`

	// Relationships
	FactProductMovements []FactProductMovement `gorm:"foreignKey:FechaKey"`
}

// TableName overrides the default table name.
func (DimFecha) TableName() string {
	return "dim_fecha"
}

// DimCliente represents the dim_cliente table.
type DimCliente struct {
	ID            int        `gorm:"column:id;primaryKey;autoIncrement"`
	ClienteUUID   *uuid.UUID `gorm:"column:cliente_uuid;type:uuid;unique"`
	Nombre        *string    `gorm:"column:nombre"`
	CreadoEn      *time.Time `gorm:"column:creado_en"`
	ActualizadoEn *time.Time `gorm:"column:actualizado_en"`

	// Relationships
	FactProductMovements []FactProductMovement `gorm:"foreignKey:ClienteID"`
}

// TableName overrides the default table name.
func (DimCliente) TableName() string {
	return "dim_cliente"
}

// DimProducto represents the dim_producto table.
type DimProducto struct {
	ID              int        `gorm:"column:id;primaryKey;autoIncrement"`
	ProductoUUID    *uuid.UUID `gorm:"column:producto_uuid;type:uuid;unique"`
	ReferencialUUID *uuid.UUID `gorm:"column:referencial_uuid;type:uuid"`
	Nombre          *string    `gorm:"column:nombre"`
	Descripcion     *string    `gorm:"column:descripcion"`
	Stock           *int       `gorm:"column:stock"`
	Status          *string    `gorm:"column:status"`
	ClienteUUID     *uuid.UUID `gorm:"column:cliente_uuid;type:uuid"`
	CreadoEn        *time.Time `gorm:"column:creado_en"`
	ActualizadoEn   *time.Time `gorm:"column:actualizado_en"`

	// Relationships
	SKUs                 []DimSKU              `gorm:"foreignKey:ProductoUUID;references:ProductoUUID"`
	FactProductMovements []FactProductMovement `gorm:"foreignKey:ProductoID"`
}

// TableName overrides the default table name.
func (DimProducto) TableName() string {
	return "dim_producto"
}

// DimSKU represents the dim_sku table.
type DimSKU struct {
	ID            int          `gorm:"column:id;primaryKey;autoIncrement"`
	SKUUUID       *uuid.UUID   `gorm:"column:sku_uuid;type:uuid;unique"`
	Nombre        *string      `gorm:"column:nombre"`
	Status        *bool        `gorm:"column:status"`
	ProductoUUID  *uuid.UUID   `gorm:"column:producto_uuid;type:uuid"`
	Producto      *DimProducto `gorm:"foreignKey:ProductoUUID;references:ProductoUUID"`
	CreadoEn      *time.Time   `gorm:"column:creado_en"`
	ActualizadoEn *time.Time   `gorm:"column:actualizado_en"`

	// Relationships
	FactProductMovements []FactProductMovement `gorm:"foreignKey:SKUID"`
}

// TableName overrides the default table name.
func (DimSKU) TableName() string {
	return "dim_sku"
}

// DimTipoMovimiento represents the dim_tipo_movimiento table.
type DimTipoMovimiento struct {
	ID          int     `gorm:"column:id;primaryKey;autoIncrement"`
	TipoUUID    *int    `gorm:"column:tipo_uuid;unique"`
	Nombre      *string `gorm:"column:nombre"`
	Descripcion *string `gorm:"column:descripcion"`
	Direccion   *int16  `gorm:"column:direccion"`

	// Relationships
	FactProductMovements []FactProductMovement `gorm:"foreignKey:TipoMovimientoID"`
}

// TableName overrides the default table name.
func (DimTipoMovimiento) TableName() string {
	return "dim_tipo_movimiento"
}

// DimUsuario represents the dim_usuario table.
type DimUsuario struct {
	ID            int        `gorm:"column:id;primaryKey;autoIncrement"`
	UsuarioUUID   *uuid.UUID `gorm:"column:usuario_uuid;type:uuid;unique"`
	Nombre        *string    `gorm:"column:nombre"`
	Apellidos     *string    `gorm:"column:apellidos"`
	Email         *string    `gorm:"column:email"`
	Admin         *bool      `gorm:"column:admin"`
	ClienteUUID   *uuid.UUID `gorm:"column:cliente_uuid;type:uuid"`
	CreadoEn      *time.Time `gorm:"column:creado_en"`
	ActualizadoEn *time.Time `gorm:"column:actualizado_en"`

	// Relationships
	FactProductMovements []FactProductMovement `gorm:"foreignKey:UsuarioID"`
}

// TableName overrides the default table name.
func (DimUsuario) TableName() string {
	return "dim_usuario"
}

// DimSolicitud represents the dim_solicitud table.
type DimSolicitud struct {
	ID                 int        `gorm:"column:id;primaryKey;autoIncrement"`
	SolicitudUUID      *uuid.UUID `gorm:"column:solicitud_uuid;type:uuid;unique"`
	ClienteUUID        *uuid.UUID `gorm:"column:cliente_uuid;type:uuid"`
	TipoMovimientoUUID *int       `gorm:"column:tipo_movimiento_uuid"`
	Status             *string    `gorm:"column:status"`
	CreadoEn           *time.Time `gorm:"column:creado_en"`
	ActualizadoEn      *time.Time `gorm:"column:actualizado_en"`

	// Relationships
	FactProductMovements []FactProductMovement `gorm:"foreignKey:SolicitudID"`
}

// TableName overrides the default table name.
func (DimSolicitud) TableName() string {
	return "dim_solicitud"
}

// FactProductMovement represents the fact_product_movement table.
type FactProductMovement struct {
	ID               int                `gorm:"column:id;primaryKey;autoIncrement"`
	MovimientoUUID   *uuid.UUID         `gorm:"column:movimiento_uuid;type:uuid;unique"`
	FechaKey         int                `gorm:"column:fecha_key;not null"`
	Fecha            *DimFecha          `gorm:"foreignKey:FechaKey;references:FechaKey"`
	ClienteID        int                `gorm:"column:cliente_id;not null"`
	Cliente          *DimCliente        `gorm:"foreignKey:ClienteID;references:ID"`
	ProductoID       int                `gorm:"column:producto_id;not null"`
	Producto         *DimProducto       `gorm:"foreignKey:ProductoID;references:ID"`
	SKUID            *int               `gorm:"column:sku_id"`
	SKU              *DimSKU            `gorm:"foreignKey:SKUID;references:ID"`
	TipoMovimientoID int                `gorm:"column:tipo_movimiento_id;not null"`
	TipoMovimiento   *DimTipoMovimiento `gorm:"foreignKey:TipoMovimientoID;references:ID"`
	SolicitudID      *int               `gorm:"column:solicitud_id"`
	Solicitud        *DimSolicitud      `gorm:"foreignKey:SolicitudID;references:ID"`
	UsuarioID        *int               `gorm:"column:usuario_id"`
	Usuario          *DimUsuario        `gorm:"foreignKey:UsuarioID;references:ID"`
	Cantidad         int                `gorm:"column:cantidad;not null"`
	Signo            int                `gorm:"column:signo;not null"`
	CreatedAt        *time.Time         `gorm:"column:created_at"`
	UpdatedAt        *time.Time         `gorm:"column:updated_at"`
}

// TableName overrides the default table name.
func (FactProductMovement) TableName() string {
	return "fact_product_movement"
}
