package models

import (
	"encoding/json"
	"time"
)

type Basket struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Data      string    `gorm:"type:varchar(2048)" json:"data"`
	State     bool      `json:"state" jsonFormat:"COMPLETED,PENDING"`
}

func (b *Basket) MarshalJSON() ([]byte, error) {
	type Alias Basket
	state := "PENDING"
	if b.State {
		state = "COMPLETED"
	}
	return json.Marshal(&struct {
		*Alias
		State string `json:"state"`
	}{
		Alias:  (*Alias)(b),
		State: state,
	})
}
