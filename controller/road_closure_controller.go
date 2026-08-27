package controller

import (
	"github.com/CollinShriner/go-practice-md-traffic/handling"
	"github.com/CollinShriner/go-practice-md-traffic/service"
	"github.com/gin-gonic/gin"
)

type RoadClosureController struct {
	roadClosureService *service.RoadClosureSerivce
}

func NewRoadClosureController(newRoadClosureService *service.RoadClosureSerivce) RoadClosureController {
	return RoadClosureController{roadClosureService: newRoadClosureService}
}

type RoadClosureQueryParameters struct {
	Longitude float64 `form:"longitude" binding:"required"`
	Latitude  float64 `form:"latitude" binding:"required"`
}

func (controller *RoadClosureController) GetClosestRoadClosure(context *gin.Context) {
	var queryParameters RoadClosureQueryParameters
	if err := context.ShouldBindQuery(&queryParameters); err != nil {
		context.Error(handling.BadRequestError(err.Error()))
		return
	}

	result, err := controller.roadClosureService.FindClosestRoadClosure(queryParameters.Longitude, queryParameters.Latitude)

	if err != nil {
		context.Error(err)
		return
	}

	context.IndentedJSON(200, result)
}

func (controller *RoadClosureController) GetAllRoadClosures(context *gin.Context) {

	result, err := controller.roadClosureService.FindRoadClosures()

	if err != nil {
		context.Error(err)
		return
	}

	context.IndentedJSON(200, result)
}
