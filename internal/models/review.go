package models

import (
	"net"
	"time"

	uuid "github.com/google/uuid"
)

type Review struct {
    UserID     string `json:"user_id"`
    ProductID  string `json:"product_id"`
    EventID    string `json:"event_id"`
    Rating     int16  `json:"rating"`
    ReviewText string `json:"review_text"`
    IPAddress  net.IP `json:"-"`
}


type ReviewResponse struct {
	ID   	uuid.UUID `json:"id"`
	UserID     string `json:"user_id"`
    ProductID  string `json:"product_id"`
    EventID    string `json:"event_id"`
    Rating     int16  `json:"rating"`
    ReviewText string `json:"review_text"`
	CreatedAt time.Time `json:"submitted_at"`	
}

