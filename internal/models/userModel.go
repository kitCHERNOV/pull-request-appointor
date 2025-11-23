package models

// User model
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	isActive bool
}

func (u User) IsActive() bool {
	return u.isActive
}

