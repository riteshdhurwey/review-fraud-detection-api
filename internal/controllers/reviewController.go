package controllers

import (
	"fmt"
	"net"

	"fraud-detection-api/internal/models"
	"fraud-detection-api/internal/services"

	"github.com/gin-gonic/gin"
	uuid "github.com/google/uuid"
)

type ReviewController struct {
	service *services.ReviewService
}

func NewReviewController(service *services.ReviewService) *ReviewController {
	return &ReviewController{
		service: service,
	}
}

func (rc *ReviewController) CreateReview(c *gin.Context) {
	var review models.Review

	if err := c.ShouldBindJSON(&review); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	review.IPAddress = net.ParseIP(c.ClientIP())

	err := rc.service.CreateReview(c.Request.Context(), review)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "review created successfully",
	})
}


func (rc *ReviewController) GetReviewByID(c *gin.Context) {

	reviewID, err := uuid.Parse(c.Param("id"))
if err != nil {
    c.JSON(400, gin.H{
        "error": "invalid review ID",
    })
    return
}

	fmt.Println(reviewID)

	var reviewResponse models.ReviewResponse


	reviewResponse, err = rc.service.GetReviewByID(c,reviewID)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200,gin.H{
		"Data":reviewResponse,
	})


}