package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderItem struct {
	ID           primitive.ObjectID `bson:"_id"`
	Quantity     *int               `json:"quantity" validate:"required, eq=S | eq=M | eq=L"`
	UnitPrice    *float64           `json:"unit_price" validate:"required"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
	Food_id      *string            `json:"food_id" validate:"required"`
	OrderItem_id string             `json:"order_item_id"`
	Order_id     string             `json:"order_id" validate:"required"`
}
