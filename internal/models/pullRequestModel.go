package models

// Pull Request type
const (
	OpenStatus   = "OPEN"
	MergedStatus = "MERGED"
)

type PullRequest struct {
	ID        int     `json:"id"`
	Title     string  `json:"title"`
	Author    string  `json:"author"`
	AuthorID  int     `json:"author_id"`
	Status    string  `json:"status"` // OPEN|MERGED
	Reviewers []User  `json:"reviewers"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	ClosedAt  string  `json:"closed_at"`
}

func NewPullRequest() *PullRequest {
	return &PullRequest{}
}
