package domain

import "time"

type Product struct {
	ID   int64  `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

type Warehouse struct {
	ID   int64  `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

type Stock struct {
	WarehouseID int64 `db:"warehouse_id" json:"warehouse_id"`
	ProductID   int64 `db:"product_id" json:"product_id"`
	PhysicalQty int   `db:"physical_qty" json:"physical_qty"`
	ReservedQty int   `db:"reserved_qty" json:"reserved_qty"`
}

type ReservationStatus string

const (
	StatusPending   ReservationStatus = "pending"
	StatusConfirmed ReservationStatus = "confirmed"
	StatusCancelled ReservationStatus = "cancelled"
	StatusExpired   ReservationStatus = "expired"
)

type Reservation struct {
	ID             string            `db:"id" json:"id"`
	WarehouseID    int64             `db:"warehouse_id" json:"warehouse_id"`
	Status         ReservationStatus `db:"status" json:"status"`
	IdempotencyKey string            `db:"idempotency_key" json:"-"`
	CreatedAt      time.Time         `db:"created_at" json:"created_at"`
	ExpiresAt      time.Time         `db:"expires_at" json:"expires_at"`
}

type ReservationItem struct {
	ReservationID string `db:"reservation_id" json:"-"`
	ProductID     int64  `db:"product_id" json:"product_id"`
	Quantity      int    `db:"quantity" json:"quantity"`
}
