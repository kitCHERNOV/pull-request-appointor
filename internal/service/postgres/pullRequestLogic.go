package postgres

import (
	"errors"
	_ "github.com/lib/pq"
	"pr-manager/internal/models"
)

func (c *Connection) AddPullRequest(newPR models.PullRequest) error {
	const query = "INSERT INTO pull_requests (id, title, author, status, created_at, updated_at, closed_at) VALUES ($1, $2, $3, $4, $5, $6, $7)"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(newPR.ID, newPR.Title, newPR.Author, newPR.Status, newPR.CreatedAt, newPR.UpdatedAt, newPR.ClosedAt)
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
