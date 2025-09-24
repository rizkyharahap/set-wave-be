package training

import (
	"context"
	"errors"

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
