package model

import "time"

type Project struct {
	ID string `json:"id"`
	Name string `json:"name"`
	PublicKey string `json:"public_key"`
	CreatedAt time.Time `json:"createdAt"`
}
