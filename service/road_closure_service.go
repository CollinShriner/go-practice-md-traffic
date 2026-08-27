package service

import (
	"math"
	"net/http"

	"github.com/CollinShriner/go-practice-md-traffic/handling"
	"github.com/CollinShriner/go-practice-md-traffic/model"
	"github.com/CollinShriner/go-practice-md-traffic/utility"
)

type RoadClosureSerivce struct {
	client *http.Client
}

func NewRoadClosureService(newClient *http.Client) RoadClosureSerivce {
	return RoadClosureSerivce{client: newClient}
}

func (service *RoadClosureSerivce) FindClosestRoadClosure(longitude float64, latitude float64) (model.ClosestRoadClosure, error) {
	var closestRoadClosure model.ClosestRoadClosure

	var passedCoordinates = [2]float64{longitude, latitude}

	roadClosures, err := service.FindRoadClosures()

	if err != nil {
		return closestRoadClosure, err
	}

	closestRoadClosure.Distance = math.MaxFloat64

	for _, roadClosure := range roadClosures {
		currentDistance, err := roadClosure.Location.CalculateDistanceFrom(passedCoordinates)

		if err != nil {
			return closestRoadClosure, handling.BadRequestError(err.Error())
		}

		if currentDistance < closestRoadClosure.Distance {
			closestRoadClosure.Closest = roadClosure
			closestRoadClosure.Distance = currentDistance
		}
	}

	return closestRoadClosure, nil
}

func (service *RoadClosureSerivce) FindRoadClosures() ([]model.RoadClosure, error) {
	var roadClosures []model.RoadClosure

	// Free dataset provided by MD Open Data Portal: https://opendata.maryland.gov/Transportation/Maryland-Road-Closures/nigh-m2sg/about_data
	request, err := http.NewRequest(http.MethodGet, "https://opendata.maryland.gov/resource/nigh-m2sg.json", nil)

	if err != nil {
		return roadClosures, err
	}

	// Send request out to custom parser
	roadClosures, err = utility.ParsedDo[[]model.RoadClosure](service.client, request)

	if err != nil {
		return roadClosures, err
	}

	return roadClosures, nil
}
