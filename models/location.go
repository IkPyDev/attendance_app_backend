package models

type Location struct {
	ID            int64   `json:"id"`
	Lat           float64 `json:"lat"`
	Lng           float64 `json:"lng"`
	RadiusMeters  float64 `json:"radius_meters"`
}
