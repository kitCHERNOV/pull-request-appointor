package postgres

import (
	"errors"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// AssignReviewersAutomatically automatically assigns up to 2 active reviewers from the author's team
// excluding the author. If fewer than 2 candidates available, assigns available quantity (0/1)
func (c *Connection) AssignReviewersAutomatically(prID int, authorID int) error {
	// 1. Find author's team
	teamID, err := c.getAuthorTeam(authorID)
	if err != nil {
		// If author has no team, PR is created without reviewers (this is acceptable)
		return nil
	}

	// 2. Get all active team members excluding the author
	candidates, err := c.getActiveTeamMembers(teamID, authorID)
	if err != nil {
		return err
	}

	// If no candidates available, return (PR without reviewers)
	if len(candidates) == 0 {
		return nil
	}

	// 3. Select up to 2 reviewers
	reviewers := selectReviewers(candidates, 2)

	// 4. Assign reviewers to PR with review_order
	for i, reviewerID := range reviewers {
		reviewOrder := i + 1
		err = c.AddReviewerToPR(prID, reviewerID, reviewOrder)
		if err != nil {
			return err
		}
	}

	return nil
}

// getAuthorTeam finds the team_id for the given author
func (c *Connection) getAuthorTeam(authorID int) (int, error) {
	const query = "SELECT team_id FROM team_users WHERE user_id = $1 LIMIT 1"

	var teamID int
	err := c.DB.QueryRow(query, authorID).Scan(&teamID)
	if err != nil {
		return 0, err
	}

	return teamID, nil
}

// getActiveTeamMembers retrieves all active users from a team excluding the specified user
func (c *Connection) getActiveTeamMembers(teamID int, excludeUserID int) ([]int, error) {
	const query = `
		SELECT u.id FROM users u
		JOIN team_users tu ON u.id = tu.user_id
		WHERE tu.team_id = $1
		AND u.id != $2
		AND u.is_active = true
	`

	rows, err := c.DB.Query(query, teamID, excludeUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []int
	for rows.Next() {
		var userID int
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		candidates = append(candidates, userID)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return candidates, nil
}

func selectReviewers(candidates []int, maxCount int) []int {
	if len(candidates) <= maxCount {
		return candidates
	}

	shuffled := make([]int, len(candidates))
	copy(shuffled, candidates)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled[:maxCount]
}

func (c *Connection) ReassignReviewer(prID int, oldReviewerID int) error {
	status, err := c.GetPRStatus(prID)
	if err != nil {
		return err
	}

	if status == "MERGED" {
		return errors.New("cannot reassign reviewer for merged PR")
	}

	authorID, err := c.getPRAuthor(prID)
	if err != nil {
		return err
	}

	teamID, err := c.getAuthorTeam(oldReviewerID)
	if err != nil {
		return err
	}

	candidates, err := c.getActiveTeamMembersExcluding(teamID, []int{oldReviewerID, authorID})
	if err != nil {
		return err
	}

	if len(candidates) == 0 {
		return errors.New("no available candidates for reassignment")
	}

	newReviewerID := candidates[rand.Intn(len(candidates))]

	const query = `
		UPDATE pull_request_reviewers
		SET reviewer_id = $1
		WHERE pull_request_id = $2 AND reviewer_id = $3
	`

	result, err := c.DB.Exec(query, newReviewerID, prID, oldReviewerID)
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

func (c *Connection) getPRAuthor(prID int) (int, error) {
	const query = "SELECT author FROM pull_requests WHERE id = $1"

	var authorName string
	err := c.DB.QueryRow(query, prID).Scan(&authorName)
	if err != nil {
		return 0, err
	}

	const userQuery = "SELECT id FROM users WHERE name = $1"
	var authorID int
	err = c.DB.QueryRow(userQuery, authorName).Scan(&authorID)
	if err != nil {
		return 0, err
	}

	return authorID, nil
}

func (c *Connection) getActiveTeamMembersExcluding(teamID int, excludeUserIDs []int) ([]int, error) {
	const query = `
		SELECT u.id FROM users u
		JOIN team_users tu ON u.id = tu.user_id
		WHERE tu.team_id = $1
		AND u.is_active = true
	`

	rows, err := c.DB.Query(query, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []int
	for rows.Next() {
		var userID int
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}

		excluded := false
		for _, excludeID := range excludeUserIDs {
			if userID == excludeID {
				excluded = true
				break
			}
		}

		if !excluded {
			candidates = append(candidates, userID)
		}
	}

	return candidates, rows.Err()
}
