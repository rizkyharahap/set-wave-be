package training

import (
	"context"
	"errors"

	"github.com/rizkyharahap/swimo-api/internal/app/training/dto"
	"github.com/rizkyharahap/swimo-api/internal/app/training/entity"
)

var (
	ErrTrainingNotFound        = errors.New("training not found")
	ErrTrainingSessionNotFound = errors.New("no training sessions found")
)

// TrainingUsecase defines the contract for fetching a training by ID.
type TrainingUsecase interface {
	GetById(ctx context.Context, id string) (*entity.Training, error)
	GetLastTraining(ctx context.Context, userID string) (*entity.TrainingSession, error)
	GetList(ctx context.Context, req *dto.TrainingListRequest) ([]dto.TrainingItemResponse, int, error)
}

type trainingUsecase struct {
	repo TrainingRepository
}

func NewTrainingUsecase(repo TrainingRepository) TrainingUsecase {
	return &trainingUsecase{repo: repo}
}

func (uc *trainingUsecase) GetById(ctx context.Context, id string) (*entity.Training, error) {
	tr, err := uc.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	if tr == nil {
		return nil, ErrTrainingNotFound
	}
	return tr, nil
}

func (uc *trainingUsecase) GetLastTraining(ctx context.Context, userID string) (*entity.TrainingSession, error) {
	session, err := uc.repo.GetLastByUserId(ctx, userID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, ErrTrainingSessionNotFound
	}
	return session, nil
}

func (uc *trainingUsecase) GetList(ctx context.Context, req *dto.TrainingListRequest) ([]dto.TrainingItemResponse, int, error) {
	trainings, total, err := uc.repo.GetList(ctx, req)
	if err != nil {
		return nil, 0, err
	}

	// Map entities to DTOs
	var trainingItems []dto.TrainingItemResponse
	for _, training := range trainings {
		trainingItems = append(trainingItems, dto.TrainingItemResponse{
			ID:           training.ID,
			Level:        training.Level,
			Name:         training.Name,
			Descriptions: training.Descriptions,
			ThumbnailURL: training.ThumbnailURL,
		})
	}

	// Calculate pagination
	totalPages := 0
	if total > 0 {
		totalPages = (total + req.GetLimit() - 1) / req.GetLimit()
	}

	return trainingItems, totalPages, nil
}
