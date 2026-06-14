package services

import (
	"context"
	"errors"
	"fraud-detection-api/internal/models"
	"fraud-detection-api/internal/repository"

	uuid "github.com/google/uuid"
)

type ReviewService struct {
	repo * repository.ReviewRepo
}

var (
    ErrReviewNotFound = errors.New("review not found")
)

func NewReviewService(repo *repository.ReviewRepo) *ReviewService{
	return &ReviewService{
		repo : repo,
	}
}


func (s *ReviewService) CreateReview(ctx context.Context,r models.Review) error{
	
	if r.Rating < 1 || r.Rating > 5 {
		return errors.New("rating must be between 1 and 5")
	}

	err := s.repo.SaveReview(ctx, r)
	if err != nil {
		return err
	}

	return nil
}

func (s *ReviewService) GetReviewByID(ctx context.Context, id uuid.UUID) (models.ReviewResponse, error) {

    review, err := s.repo.FindReviewByID(ctx, id)
    if err != nil {

        return models.ReviewResponse{}, ErrReviewNotFound
    }

    return review, nil
}