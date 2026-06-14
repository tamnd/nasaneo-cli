package nasaneo

// NEO is a near-Earth asteroid record.
type NEO struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Hazardous         bool    `json:"hazardous"`
	MagnitudeH        float64 `json:"magnitude_h"`
	DiamMinKm         float64 `json:"diam_min_km"`
	DiamMaxKm         float64 `json:"diam_max_km"`
	CloseApproachDate string  `json:"close_approach_date"`
	MissDistAU        string  `json:"miss_dist_au"`
	MissDistLunar     string  `json:"miss_dist_lunar"`
	MissDistKm        string  `json:"miss_dist_km"`
	VelocityKPS       string  `json:"velocity_kps"`
	URL               string  `json:"url"`
}

// Stats holds the total NEO database counts.
type Stats struct {
	NEOCount           int `json:"neo_count"`
	CloseApproachCount int `json:"close_approach_count"`
}
