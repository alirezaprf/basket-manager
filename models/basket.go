package models

import (
	"encoding/json"
	"errors"
	"time"
)

type Basket struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Data      string    `gorm:"type:jsonb;size:2048;default:{}" json:"data"`
	State     bool      `json:"state" jsonFormat:"COMPLETED,PENDING"`

	// Foreign key to User
	UserID uint `json:"-"`
	User   User `gorm:"foreignKey:UserID" json:"-"`
}

// MarshalJSON customizes the JSON marshaling for the Basket struct.
func (b Basket) MarshalJSON() ([]byte, error) {
	stateStr := "PENDING"
	if b.State {
		stateStr = "COMPLETED"
	}

	type Alias Basket
	return json.Marshal(&struct {
		*Alias
		State string `json:"state"`
	}{
		Alias: (*Alias)(&b),
		State: stateStr,
	})
}

// UnmarshalJSON customizes the JSON unmarshaling for the Basket struct.
func (b *Basket) UnmarshalJSON(data []byte) error {
	type Alias Basket
	aux := &struct {
		State string `json:"state"`
		*Alias
	}{
		Alias: (*Alias)(b),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if aux.State != "" && aux.State != "PENDING" && aux.State != "COMPLETED" {
		return errors.New("unknown basket state")
	}
	b.State = aux.State == "COMPLETED"
	return nil
}
