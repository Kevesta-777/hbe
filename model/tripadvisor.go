package model

type TripAdvisorInfo struct {
	TripAdvisorId  int64   `json:"tripAdvisorId"`
	Rating         float64 `json:"rating"`
	RatingImageUrl string  `json:"ratingImageUrl"`
	Counter        int     `json:"counter"`
}
