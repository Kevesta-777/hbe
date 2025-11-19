package model

import "time"

type Report struct {
	Id           int       `json:"id"`
	Name         string    `json:"name"`
	RelativePath string    `json:"relativePath"`
	CreatedAt    time.Time `json:"createdAt"`
	Status       int       `json:"status"`
}
