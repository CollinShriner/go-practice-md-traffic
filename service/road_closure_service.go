package service

import (
	"math"
	"net/http"

	"github.com/CollinShriner/go-practice-md-traffic/handling"
	"github.com/CollinShriner/go-practice-md-traffic/model"
	"github.com/CollinShriner/go-practice-md-traffic/utility"
)

// Service struct to handle interacting with the datasource and other business logic
type RoadClosureSerivce struct {
	// Don't want client being accessed outside of service so make it private
	client *http.Client
}

// Client should only ever need to be set when the service is created
func NewRoadClosureService(newClient *http.Client) RoadClosureSerivce {
	return RoadClosureSerivce{client: newClient}
}

// While this is not the most efficient way to handle finding the closest point O(N) time complexity
// for practice purposes this is good enough. Would be better to utilize MongoDB's geospatial queries OR
// if needed to be in memory, cache the RoadClosures in a Tree and use that to perform closest calculation O(logN)
func (service *RoadClosureSerivce) FindClosestRoadClosure(longitude float64, latitude float64) (model.ClosestRoadClosure, error) {
	var closestRoadClosure model.ClosestRoadClosure

	var passedCoordinates = [2]float64{longitude, latitude}

	// Query for road closures
	roadClosures, err := service.FindRoadClosures()

	if err != nil {
		return closestRoadClosure, err
	}

	// Set the closest distance to max float64 to ensure first pass of loop always replaces this value
	closestRoadClosure.Distance = math.MaxFloat64

	// Loop through road closures to find closest one
	for _, roadClosure := range roadClosures {
		currentDistance, err := roadClosure.Location.CalculateDistanceFrom(passedCoordinates)

		// While I don't like checking every iteration for an error on something that will only throw the first time,
		// I wanted to keep the validation in the CalculateDistanceFrom function and this is more readable.
		// Also, from my research, these nil checks are cheap
		if err != nil {
			return closestRoadClosure, handling.BadRequestError(err.Error())
		}

		// If we find a closer distance, update the closestRoadClosure
		if currentDistance < closestRoadClosure.Distance {
			closestRoadClosure.Closest = roadClosure
			closestRoadClosure.Distance = currentDistance
		}
	}

	return closestRoadClosure, nil
}

// All this function does is make a request using the service's client to the dataset API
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
