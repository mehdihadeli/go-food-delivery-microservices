package productmodels

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

// Product model.
type Product struct {
	ID          uuid.UUID `json:"Id"`
	Name        string
	Description string
	Price       float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
