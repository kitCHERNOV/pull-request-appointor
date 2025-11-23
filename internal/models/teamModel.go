package models

// Type model
type Team struct {
	ID        int    `json:"id"`
	TeamName  string `json:"team_name"`
	TeamUsers []User `json:"team_users"`
}
