package model

import (
	"fmt"
	"math"
)

// Private constant to use in the Haversine formula
const earthRadiusMiles = 3959.8

type Location struct {
	// Follows longitude, latitude in that order to match datasource ordering
	Coordinates [2]float64 `json:"coordinates"`
}

// Uses the Haversine formula to calculate the distance from another set of coordinates
func (loc Location) CalculateDistanceFrom(coordinates [2]float64) (float64, error) {
	var distance float64

	passedLongitude := coordinates[0]
	passedLatitude := coordinates[1]

	// Validate the passed coordinates are actually valid
	if math.Abs(passedLongitude) > 180 {
		return distance, fmt.Errorf("Invalid longitude of %v, longitude must be between -180 and 180", passedLongitude)
	}

	if math.Abs(passedLatitude) > 90 {
		return distance, fmt.Errorf("Invalid latitude of %v, latitude must be between -90 and 90", passedLatitude)
	}

	thisLongitude := loc.Coordinates[0]
	thisLatitude := loc.Coordinates[1]

	// Convert latitude to radians
	passedLatitudeRadians := toRadians(passedLatitude)
	thisLatitudeRadians := toRadians(thisLatitude)
	// Convert difference between points to radians
	latitudeDifferenceRadians := toRadians(thisLatitude - passedLatitude)
	longitudeDifferenceRadians := toRadians(thisLongitude - passedLongitude)

	// This is a in the Haversine formula which looks like:
	// a = sin(longitudeDifferenceRadians/2)^2 + cos(passedLatitudeRadians) * cos(thisLatitudeRadians) * sin(longitudeDifferenceRadians/2)^2
	preSqrt := math.Pow(math.Sin(latitudeDifferenceRadians/2), 2) +
		math.Cos(passedLatitudeRadians)*math.Cos(thisLatitudeRadians)*math.Pow(math.Sin(longitudeDifferenceRadians/2), 2)

	// Final distance calculation in miles
	distance = 2 * earthRadiusMiles * math.Atan2(math.Sqrt(preSqrt), math.Sqrt(1-preSqrt))

	return distance, nil
}

// Helper function to make radian conversion more readable
func toRadians(coordinate float64) float64 {
	return coordinate * math.Pi / 180
}
