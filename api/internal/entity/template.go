package entity

import (
	"time"

	"github.com/google/uuid"
)

type Template struct {
	Id        uuid.UUID `json:"id"`
	UserId    uuid.UUID `json:"userId"`
	Name      string    `json:"name"`
	Html      string    `json:"html"`
	Json      string    `json:"json"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
