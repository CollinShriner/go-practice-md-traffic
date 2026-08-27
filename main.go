package main

import (
	"net/http"
	"time"

	"github.com/CollinShriner/go-practice-md-traffic/controller"
	"github.com/CollinShriner/go-practice-md-traffic/handling"
	"github.com/CollinShriner/go-practice-md-traffic/service"
	"github.com/gin-gonic/gin"
)

func main() {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	roadClosuerService := service.NewRoadClosureService(client)

	roadClosuerController := controller.NewRoadClosureController(&roadClosuerService)

	router := gin.Default()

	router.Use(handling.GlobalErrorHandlerFunc())

	router.GET("/roadclosures", roadClosuerController.GetAllRoadClosures)

	router.GET("/roadclosures/closest", roadClosuerController.GetClosestRoadClosure)

	router.Run("localhost:8080")
}
