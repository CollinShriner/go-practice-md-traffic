# go-practice-md-traffic
## Overview
This project is a simple app that uses data provided by [Maryland's Open Data Portal](https://opendata.maryland.gov/Transportation/Maryland-Road-Closures/nigh-m2sg/about_data) to return information regarding road closures. All code in this repository was created to practice using the Go programming language.

## Endpoints
### `/roadclosures`
#### Parameters
This endpoint does not accept any parameters
#### Returns
A list of all road closures provided by [Maryland's Open Data Portal](https://opendata.maryland.gov/Transportation/Maryland-Road-Closures/nigh-m2sg/about_data)
##### Example JSON Response
```json
[
  {
    "county": "example",
    "incident": "description",
    "direction": "East",
    "lanes": "left lane",
    "created": "01/31/1970",
    "updated": "02/01/1970",
    "location": {
      "coordinates": [
            -1.0,
            2.0
      ]
    }
  }
]
```

### `/roadclosures/closest`
#### Parameters
Accepts two query parameters:
* latitude: latitude (in decimal degrees) from the point you want to find the closest road closure to (-90 to 90)
* longitude: longitude (in decimal degrees) from the point you want to find the closest road closure to (-180 to 180)
#### Returns
Closest road closure to specified coordinates along with the distance to that road closure (in miles)
##### Example JSON Response
```json
{
  "distanceMiles": 1.2
  "closest": {
    "county": "example",
    "incident": "description",
    "direction": "East",
    "lanes": "left lane",
    "created": "01/31/1970",
    "updated": "02/01/1970",
    "location": {
      "coordinates": [
            -1.0,
            2.0
      ]
    }
  }
}
```
