package model

type RoadClosure struct {
	County     string   `json:"county"`
	Incident   string   `json:"incident"`
	Direction  string   `json:"direction"`
	Lanes      string   `json:"lanes"`
	Created    string   `json:"created"`
	UpdatedStr string   `json:"updated"`
	Location   Location `json:"location"`
}

type ClosestRoadClosure struct {
	Distance float64     `json:"distanceMiles"`
	Closest  RoadClosure `json:"closest"`
}
