package entity

import "time"

type Account struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	FirstName   string    `json:"first_name"`
	DisplayName string    `json:"display_name"`
	JoinedAt    time.Time `json:"joined_at"`

	State string `json:"state"`
	CurrentLobby string `json:"current_lobby"`
}

func (a Account) EntityID() ID {
	return NewID("account", a.ID)
}
