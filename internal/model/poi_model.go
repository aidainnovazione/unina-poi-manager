package model

import "time"

type Poi struct {
	ID          int32
	Name        string
	Description *string
	Latitude    float64
	Longitude   float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	User        string
	Tenant      string
}
