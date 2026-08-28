package model

import (
	"fmt"
	"math"
	"testing"
)

// Check to ensure longitude validation is working as expected
func TestInvalidLongitude(t *testing.T) {
	testLocation := Location{Coordinates: [2]float64{0, 0}}
	invalidLongitudes := []float64{180.1, -180.1, 200, -200}

	for _, longitude := range invalidLongitudes {
		_, err := testLocation.CalculateDistanceFrom([2]float64{longitude, 0})

		if err == nil {
			t.Errorf("Invalid longitude '%v' did not return an error", longitude)
			continue
		}

		if err.Error() != fmt.Sprintf("Invalid longitude of %v, longitude must be between -180 and 180", longitude) {
			t.Errorf("Invalid longitude '%v' returned incorrect error message: '%s'", longitude, err.Error())
		}
	}
}

// Check to ensure latitude validation is working as expected
func TestInvalidLatitudes(t *testing.T) {
	testLocation := Location{Coordinates: [2]float64{0, 0}}
	invalidLatitudes := []float64{90.1, -90.1, 200, -200}

	for _, latitude := range invalidLatitudes {
		_, err := testLocation.CalculateDistanceFrom([2]float64{0, latitude})

		if err == nil {
			t.Errorf("Invalid latitude '%v' did not return an error", latitude)
			continue
		}

		if err.Error() != fmt.Sprintf("Invalid latitude of %v, latitude must be between -90 and 90", latitude) {
			t.Errorf("Invalid latitude '%v' returned incorrect error message: '%s'", latitude, err.Error())
		}
	}
}

// The distance of the CalculateDistanceFrom function will never be perfect since we use an approximation for the Earth's radius.
// This is more testing that if we make changes to the function, results stay consistent.
// This test also shows off a basic Table Driven Test explained here: https://go.dev/wiki/TableDrivenTests
func TestCalculatingDistance(t *testing.T) {
	testStructs := []struct {
		TestName         string
		TestLocation     Location
		TestCoordinates  [2]float64
		ExpectedDistance float64
	}{
		{"Same Coordinates", Location{Coordinates: [2]float64{45, 45}}, [2]float64{45, 45}, 0},
		{"Opposite Sides Longitude", Location{Coordinates: [2]float64{180, 0}}, [2]float64{0, 0}, 12440.08},
		{"Opposite Sides Longitude Negative", Location{Coordinates: [2]float64{-180, 0}}, [2]float64{0, 0}, 12440.08},
		{"Opposite Sides Latitude", Location{Coordinates: [2]float64{0, 90}}, [2]float64{0, -90}, 12440.08},
		{"Opposite Sides Latitude Mirrored", Location{Coordinates: [2]float64{0, -90}}, [2]float64{0, 90}, 12440.08},
		{"Arbitrary Points", Location{Coordinates: [2]float64{12.3, 45.6}}, [2]float64{78.9, -12.3}, 5746.56},
	}

	for _, test := range testStructs {
		t.Run(test.TestName, func(t *testing.T) {
			result, err := test.TestLocation.CalculateDistanceFrom(test.TestCoordinates)

			if err != nil {
				t.Fatalf("Unexpected error occurred: '%s'", err.Error())
			}

			roundedResult := roundToHundredths(result)

			if roundedResult != test.ExpectedDistance {
				t.Errorf("CalculateDistanceFrom returned incorrect distance of '%v' instead of '%v'", roundedResult, test.ExpectedDistance)
			}
		})
	}
}

// Basic helper function to make rounding easier
func roundToHundredths(toRound float64) float64 {
	return math.Round(toRound*100) / 100
}
