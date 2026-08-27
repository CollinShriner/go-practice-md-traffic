package model

import (
	"fmt"
	"math"
)

const earthRadiusMiles = 3959.8

type Location struct {
	// follows longitude, latitude in that order
	Coordinates [2]float64 `json:"coordinates"`
}

func (loc Location) CalculateDistanceFrom(coordinates [2]float64) (float64, error) {
	var distance float64

	passedLongitude := coordinates[0]
	passedLatitude := coordinates[1]

	if math.Abs(passedLongitude) > 180 {
		return distance, fmt.Errorf("Invalid longitude of %v, longitude must be between -180 and 180", passedLongitude)
	}

	if math.Abs(passedLatitude) > 90 {
		return distance, fmt.Errorf("Invalid latitude of %v, latitude must be between -90 and 90", passedLatitude)
	}

	thisLongitude := loc.Coordinates[0]
	thisLatitude := loc.Coordinates[1]

	passedLatitudeRadians := toRadians(passedLatitude)
	thisLatitudeRadians := toRadians(thisLatitude)
	latitudeDifferenceRadians := toRadians(thisLatitude - passedLatitude)
	longitudeDifferenceRadians := toRadians(thisLongitude - passedLongitude)

	preSqrt := math.Pow(math.Sin(latitudeDifferenceRadians/2), 2) +
		math.Cos(passedLatitudeRadians)*math.Cos(thisLatitudeRadians)*math.Pow(math.Sin(longitudeDifferenceRadians/2), 2)

	distance = 2 * earthRadiusMiles * math.Atan2(math.Sqrt(preSqrt), math.Sqrt(1-preSqrt))

	return distance, nil
}

func toRadians(coordinate float64) float64 {
	return coordinate * math.Pi / 180
}
