package postgres

import (
	"errors"
	"pr-manager/internal/models"

	_ "github.com/lib/pq"
)

func (c *Connection) AddPullRequest(newPR models.PullRequest) error {
	const query = "INSERT INTO pull_requests (id, title, author, status) VALUES ($1, $2, $3, $4)"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(newPR.ID, newPR.Title, newPR.Author, newPR.Status)
	if err != nil {
		return err
	}

	return nil
}

func (c *Connection) UpdatePullRequest(pr models.PullRequest) error {
	const query = "UPDATE pull_requests SET title = $1, author = $2, status = $3, updated_at = $4, closed_at = $5 WHERE id = $6"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(pr.Title, pr.Author, pr.Status, pr.UpdatedAt, pr.ClosedAt, pr.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("pull request not found")
	}

	return nil
}

func (c *Connection) DeletePullRequest(prID int) error {
	const query = "DELETE FROM pull_requests WHERE id = $1"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(prID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("pull request not found")
	}

	return nil
}

func (c *Connection) AddReviewerToPR(prID, reviewerID, reviewOrder int) error {
	const query = "INSERT INTO pull_request_reviewers (pull_request_id, reviewer_id, review_order) VALUES ($1, $2, $3)"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(prID, reviewerID, reviewOrder)
	if err != nil {
		return err
	}

	return nil
}

func (c *Connection) RemoveReviewerFromPR(prID, reviewerID int) error {
	const query = "DELETE FROM pull_request_reviewers WHERE pull_request_id = $1 AND reviewer_id = $2"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(prID, reviewerID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("reviewer not found in pull request")
	}

	return nil
}

// GetPRStatus retrieves the status of a pull request
func (c *Connection) GetPRStatus(prID int) (string, error) {
	const query = "SELECT status FROM pull_requests WHERE id = $1"

	var status string
	err := c.DB.QueryRow(query, prID).Scan(&status)
	if err != nil {
		return "", err
	}

	return status, nil
}

// GetPullRequests retrieves all pull requests with their reviewers
func (c *Connection) GetPullRequests() ([]models.PullRequest, error) {
	const query = "SELECT id, title, author, status, created_at, updated_at, closed_at FROM pull_requests"

	rows, err := c.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pullRequests []models.PullRequest
	for rows.Next() {
		var pr models.PullRequest
		var updatedAt, closedAt *string

		if err := rows.Scan(&pr.ID, &pr.Title, &pr.Author, &pr.Status, &pr.CreatedAt, &updatedAt, &closedAt); err != nil {
			return nil, err
		}

		if updatedAt != nil {
			pr.UpdatedAt = *updatedAt
		}
		if closedAt != nil {
			pr.ClosedAt = *closedAt
		}

		// Get reviewers for this PR
		reviewers, err := c.getReviewersForPR(pr.ID)
		if err != nil {
			return nil, err
		}
		pr.Reviewers = reviewers

		pullRequests = append(pullRequests, pr)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return pullRequests, nil
}

// GetPullRequestByID retrieves a single pull request by ID
func (c *Connection) GetPullRequestByID(prID int) (*models.PullRequest, error) {
	const query = "SELECT id, title, author, status, created_at, updated_at, closed_at FROM pull_requests WHERE id = $1"

	var pr models.PullRequest
	var updatedAt, closedAt *string

	err := c.DB.QueryRow(query, prID).Scan(&pr.ID, &pr.Title, &pr.Author, &pr.Status, &pr.CreatedAt, &updatedAt, &closedAt)
	if err != nil {
		return nil, err
	}

	if updatedAt != nil {
		pr.UpdatedAt = *updatedAt
	}
	if closedAt != nil {
		pr.ClosedAt = *closedAt
	}

	// Get reviewers
	reviewers, err := c.getReviewersForPR(pr.ID)
	if err != nil {
		return nil, err
	}
	pr.Reviewers = reviewers

	return &pr, nil
}

// getReviewersForPR retrieves all reviewers for a specific PR
func (c *Connection) getReviewersForPR(prID int) ([]models.User, error) {
	const query = `
		SELECT u.id, u.name, u.is_active
		FROM users u
		JOIN pull_request_reviewers prr ON u.id = prr.reviewer_id
		WHERE prr.pull_request_id = $1
		ORDER BY prr.review_order
	`

	rows, err := c.DB.Query(query, prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviewers []models.User
	for rows.Next() {
		var user models.User
		var isActive bool
		if err := rows.Scan(&user.ID, &user.Name, &isActive); err != nil {
			return nil, err
		}
		reviewers = append(reviewers, user)
	}

	return reviewers, rows.Err()
}
