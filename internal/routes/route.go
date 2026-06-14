package routes

import (
	"fraud-detection-api/internal/controllers"

	"github.com/gin-gonic/gin"
)

type Router struct {
    engine           *gin.Engine
    reviewController *controllers.ReviewController
}

func NewRouter(
    reviewController *controllers.ReviewController,
) *Router {

    return &Router{
        reviewController: reviewController,
    }
}

func (r *Router) Init(engine *gin.Engine){
	r.engine = engine
}

func (r *Router) UserRoutes(){
	user := r.engine.Group("/users")

	user.POST("/",)
}

func (r *Router) ReviewRoutes(){
	review := r.engine.Group("/reviews")
	review.POST("/",r.reviewController.CreateReview)
	review.GET("/:id",r.reviewController.GetReviewByID)
}