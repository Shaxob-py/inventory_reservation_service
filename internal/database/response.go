package database

import (
	"RestAPI/internal/domain"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
)

type ReservationItemRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

type CreateReservationRequest struct {
	WarehouseID int64                    `json:"warehouse_id"`
	Items       []ReservationItemRequest `json:"items"`
}

func CreateReservation(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idempotencyKey := r.Header.Get("Idempotency-Key")
		if idempotencyKey == "" {
			response.Error(w, http.StatusBadRequest, "Idempotency-Key header is required")
			return
		}

		// 1. Проверяем, был ли уже такой запрос
		var existing domain.Reservation
		err := db.Get(&existing, `SELECT * FROM reservations WHERE idempotency_key = $1`, idempotencyKey)
		if err == nil {
			response.JSON(w, http.StatusOK, existing)
			return
		}
		if err != sql.ErrNoRows {
			response.Error(w, http.StatusInternalServerError, "internal error")
			return
		}

		var req CreateReservationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if len(req.Items) == 0 {
			response.Error(w, http.StatusBadRequest, "at least one item required")
			return
		}
		for _, item := range req.Items {
			if item.Quantity <= 0 {
				response.Error(w, http.StatusBadRequest, "quantity must be positive")
				return
			}
		}

		// 2. Транзакция
		tx, err := db.Beginx()
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer tx.Rollback() // если Commit случится раньше — Rollback ничего не сделает

		// 3. Атомарно резервируем каждый товар
		for _, item := range req.Items {
			res, err := tx.Exec(`
				UPDATE stock
				SET reserved_qty = reserved_qty + $1
				WHERE warehouse_id = $2 AND product_id = $3
				  AND (physical_qty - reserved_qty) >= $1
			`, item.Quantity, req.WarehouseID, item.ProductID)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "internal error")
				return
			}
			rows, _ := res.RowsAffected()
			if rows == 0 {
				// либо товара нет, либо недостаточно остатка — откатываем всё
				response.Error(w, http.StatusConflict, "insufficient stock for product")
				return
			}
		}

		// 4. Создаём резервацию
		reservationID := ""
		expiresAt := time.Now().UTC().Add(15 * time.Minute)

		err = tx.Get(&reservationID, `
			INSERT INTO reservations (warehouse_id, status, idempotency_key, expires_at)
			VALUES ($1, 'pending', $2, $3)
			RETURNING id
		`, req.WarehouseID, idempotencyKey, expiresAt)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "internal error")
			return
		}

		for _, item := range req.Items {
			_, err = tx.Exec(`
				INSERT INTO reservation_items (reservation_id, product_id, quantity)
				VALUES ($1, $2, $3)
			`, reservationID, item.ProductID, item.Quantity)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "internal error")
				return
			}
		}

		if err := tx.Commit(); err != nil {
			response.Error(w, http.StatusInternalServerError, "internal error")
			return
		}

		var created domain.Reservation
		db.Get(&created, `SELECT * FROM reservations WHERE id = $1`, reservationID)
		response.JSON(w, http.StatusCreated, created)
	}
}
