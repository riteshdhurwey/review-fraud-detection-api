package repository

import (
	"context"
	"fraud-detection-api/internal/models"

	uuid "github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReviewRepo struct {
	DB *pgxpool.Pool
}

func (repo *ReviewRepo) SaveReview(ctx context.Context,r models.Review) error {
	query := `
INSERT INTO reviews (
    user_id,
    product_id,
    event_id,
    rating,
    review_text,
    ip_address
) VALUES ($1, $2, $3, $4, $5, $6)
`

	_, err := repo.DB.Exec(ctx,query,
		r.UserID,
		r.ProductID,
		r.EventID,
		r.Rating,
		r.ReviewText,
		r.IPAddress,
	)

	return err
}

func (repo *ReviewRepo) FindReviewByID (ctx context.Context,reviewId uuid.UUID) (models.ReviewResponse,error){
	query := `SELECT id, user_id, product_id, event_id, rating, review_text, submitted_at
FROM reviews WHERE id = $1`

	var reviweResponse models.ReviewResponse

	err := repo.DB.QueryRow(ctx,query,reviewId).Scan(&reviweResponse.ID,&reviweResponse.UserID,
	&reviweResponse.ProductID,
	&reviweResponse.EventID,
	&reviweResponse.Rating,
	&reviweResponse.ReviewText,
	&reviweResponse.CreatedAt)

	if err != nil {
		return reviweResponse,err
	}

	return reviweResponse,nil
}