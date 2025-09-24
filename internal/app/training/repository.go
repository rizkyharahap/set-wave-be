package training

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizkyharahap/swimo-api/internal/app/training/entity"
)

type (
	TrainingRepository interface {
		GetById(ctx context.Context, id string) (*entity.Training, error)
		GetLastByUserId(ctx context.Context, userID string) (*entity.TrainingSession, error)
	}

	trainingRepository struct{ db *pgxpool.Pool }
)

func NewTrainingRepositry(db *pgxpool.Pool) TrainingRepository { return &trainingRepository{db} }

// GetById fetches a single training by ID with its category code.
// Returns (nil, nil) if not found; the usecase maps this to a 404.
func (r *trainingRepository) GetById(ctx context.Context, id string) (*entity.Training, error) {
	const q = `
		SELECT
			id, level, name, descriptions, time_label, calories_kcal,
			thumbnail_url, video_url, content_html
		FROM trainings
		WHERE id = $1
		LIMIT 1;
	`

	row := r.db.QueryRow(ctx, q, id)

	var out entity.Training
	err := row.Scan(
		&out.ID,
		&out.Level,
		&out.Name,
		&out.Descriptions,
		&out.TimeLabel,
		&out.CaloriesKcal,
		&out.ThumbnailURL,
		&out.VideoURL,
		&out.ContentHTML,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}

// GetLastByUserId fetches the most recent training session for a user.
// Returns (nil, nil) if not found; the usecase maps this to a 404.
func (r *trainingRepository) GetLastByUserId(ctx context.Context, userID string) (*entity.TrainingSession, error) {
	const q = `
		SELECT
			id, user_id, training_id, distance, time, pace, created_at
		FROM training_sessions
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 1;
	`

	row := r.db.QueryRow(ctx, q, userID)

	var out entity.TrainingSession
	err := row.Scan(
		&out.ID,
		&out.UserID,
		&out.TrainingID,
		&out.Distance,
		&out.Time,
		&out.Pace,
		&out.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}
