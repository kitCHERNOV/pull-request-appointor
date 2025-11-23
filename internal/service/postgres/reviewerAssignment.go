package postgres

import (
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

// selectReviewers randomly selects up to maxCount reviewers from candidates
func selectReviewers(candidates []int, maxCount int) []int {
	if len(candidates) <= maxCount {
		return candidates
	}

	// Shuffle candidates
	shuffled := make([]int, len(candidates))
	copy(shuffled, candidates)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled[:maxCount]
}
