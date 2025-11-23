package models

import "sync"

type ServiceModel struct {
	mu           sync.Mutex
	Users        []User
	Teams        []Team
	PullRequests []PullRequest
}
