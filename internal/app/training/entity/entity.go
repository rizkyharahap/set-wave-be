package entity

import "time"

type (
	TrainingCategory struct {
		ID          string
		Code        string
		Name        string
		Description *string
		MET         float32
		CreatedAt   time.Time
		UpdatedAt   time.Time
	}

	Training struct {
		ID           string
		Level        string
		Name         string
		Descriptions string
		TimeLabel    string
		CaloriesKcal int
		ThumbnailURL string
		VideoURL     *string
		ContentHTML  string
		CreatedAt    time.Time
		UpdatedAt    time.Time
	}

	TrainingSession struct {
		ID         string
		UserID     string
		TrainingID *string
		Distance   int
		Time       int
		Pace       float64
		CreatedAt  time.Time
	}
)
