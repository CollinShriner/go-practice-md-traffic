package controller

import (
	"github.com/CollinShriner/go-practice-md-traffic/handling"
	"github.com/CollinShriner/go-practice-md-traffic/service"
	"github.com/gin-gonic/gin"
)

// Controller struct to handle required dependencies for endpoints
type RoadClosureController struct {
	// Kept this field private to prevent bypassing controller functions to access service
	roadClosureService *service.RoadClosureSerivce
}

// We should never have the need to change the service after the controller has been created, so we use this constructor
func NewRoadClosureController(newRoadClosureService *service.RoadClosureSerivce) RoadClosureController {
	return RoadClosureController{roadClosureService: newRoadClosureService}
}

// We use required query parameters for the GetClosestRoadClosure functions
// Private since no other file should need to use this
type roadClosureQueryParameters struct {
	Longitude float64 `form:"longitude" binding:"required"`
	Latitude  float64 `form:"latitude" binding:"required"`
}

// Function for the /roadclosures/closest endpoint
func (controller *RoadClosureController) GetClosestRoadClosure(context *gin.Context) {

	// handle required query parameters
	var queryParameters roadClosureQueryParameters
	if err := context.ShouldBindQuery(&queryParameters); err != nil {
		context.Error(handling.BadRequestError(err.Error()))
		return
	}

	// Call service to handle logic
	result, err := controller.roadClosureService.FindClosestRoadClosure(queryParameters.Longitude, queryParameters.Latitude)

	// Pass errors to gin.Context to allow Error Handlers to process
	if err != nil {
		context.Error(err)
		return
	}

	context.IndentedJSON(200, result)
}

// Function for the /roadclosures endpoint
func (controller *RoadClosureController) GetAllRoadClosures(context *gin.Context) {

	// This is really just a client call, but following MVC architecture, the service should handle making calls
	result, err := controller.roadClosureService.FindRoadClosures()

	// Pass errors to gin.Context to allow Error Handlers to process
	if err != nil {
		context.Error(err)
		return
	}

	context.IndentedJSON(200, result)
}
