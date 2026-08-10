package domain

import "time"

type Option struct {
	IdOptions int
	Text      string
}

type Poll struct {
	Id          int       `json:"id"`
	Titulo      string    `json:"title"`
	Opciones    []Option  `json:"options"`
	Estado      string    `json:"state"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatorCode string    `json:"creator_code"`
}
