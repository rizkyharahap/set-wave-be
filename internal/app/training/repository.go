package training

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizkyharahap/swimo-api/internal/app/training/dto"
	"github.com/rizkyharahap/swimo-api/internal/app/training/entity"
)

type (
	TrainingRepository interface {
		GetById(ctx context.Context, id string) (*entity.Training, error)
		GetLastByUserId(ctx context.Context, userID string) (*entity.TrainingSession, error)
		GetList(ctx context.Context, req *dto.TrainingListRequest) ([]*entity.Training, int, error)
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

// GetList fetches a paginated list of trainings with filtering and sorting
func (r *trainingRepository) GetList(ctx context.Context, req *dto.TrainingListRequest) ([]*entity.Training, int, error) {
	// Use the request directly
	trainingReq := req

	// Build base query
	baseQuery := `
		SELECT
			id, level, name, descriptions, time_label, calories_kcal,
			thumbnail_url, video_url, content_html
		FROM trainings
		WHERE 1=1
	`

	// Build count query
	countQuery := `
		SELECT COUNT(*)
		FROM trainings
		WHERE 1=1
	`

	var args []interface{}
	argCounter := 1

	// Add search filter if provided
	if trainingReq.GetSearch() != "" {
		searchCondition := ` AND (name ILIKE $` + strconv.Itoa(argCounter) +
			` OR descriptions ILIKE $` + strconv.Itoa(argCounter) +
			` OR level ILIKE $` + strconv.Itoa(argCounter) + `)`
		baseQuery += searchCondition
		countQuery += searchCondition
		args = append(args, "%"+trainingReq.GetSearch()+"%")
		argCounter++
	}

	// Add sorting
	sortOpt := trainingReq.GetSort()
	orderBy := " ORDER BY "
	switch sortOpt.Field {
	case "level":
		orderBy += "level"
	case "created_at":
		orderBy += "created_at"
	default:
		orderBy += "name"
	}

	if sortOpt.Direction == "desc" {
		orderBy += " DESC"
	} else {
		orderBy += " ASC"
	}

	baseQuery += orderBy

	// Add pagination
	limit := trainingReq.GetLimit()
	offset := trainingReq.GetOffset()
	baseQuery += ` LIMIT $` + strconv.Itoa(argCounter) + ` OFFSET $` + strconv.Itoa(argCounter+1)
	args = append(args, limit, offset)

	// Get total count
	var total int
	countErr := r.db.QueryRow(ctx, countQuery, args[:len(args)-2]...).Scan(&total)
	if countErr != nil {
		return nil, 0, countErr
	}

	// Execute main query
	rows, err := r.db.Query(ctx, baseQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var trainings []*entity.Training
	for rows.Next() {
		var training entity.Training
		err := rows.Scan(
			&training.ID,
			&training.Level,
			&training.Name,
			&training.Descriptions,
			&training.TimeLabel,
			&training.CaloriesKcal,
			&training.ThumbnailURL,
			&training.VideoURL,
			&training.ContentHTML,
		)
		if err != nil {
			return nil, 0, err
		}
		trainings = append(trainings, &training)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return trainings, total, nil
}
