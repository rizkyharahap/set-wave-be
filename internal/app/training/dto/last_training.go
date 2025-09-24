package dto

type LastTrainingResponse struct {
	Distance int     `json:"distance" example:"1500"` // distance in meters
	Time     int     `json:"time" example:"1800"`     // duration in seconds
	Pace     float64 `json:"pace" example:"2.00"`     // pace in minutes/100m
}
