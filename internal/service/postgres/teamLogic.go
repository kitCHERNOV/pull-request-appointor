package postgres

import (
	"errors"
	"pr-manager/internal/models"

	_ "github.com/lib/pq"
)

func (c *Connection) AddTeam(newTeam models.Team) error {
	const query = "INSERT INTO teams (id, team_name) VALUES ($1, $2)"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	// newTeam.ID,
	_, err = stmt.Exec(newTeam.ID, newTeam.TeamName)
	if err != nil {
		return err
	}

	return nil
}

func (c *Connection) UpdateTeam(team models.Team) error {
	const query = "UPDATE teams SET team_name = $1 WHERE id = $2"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(team.TeamName, team.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("team not found")
	}

	return nil
}

func (c *Connection) DeleteTeam(teamID int) error {
	const query = "DELETE FROM teams WHERE id = $1"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(teamID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("team not found")
	}

	return nil
}

func (c *Connection) AddUserToTeam(teamID, userID int) error {
	const query = "INSERT INTO team_users (team_id, user_id) VALUES ($1, $2)"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(teamID, userID)
	if err != nil {
		return err
	}

	return nil
}

func (c *Connection) RemoveUserFromTeam(teamID, userID int) error {
	const query = "DELETE FROM team_users WHERE team_id = $1 AND user_id = $2"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(teamID, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not in team")
	}

	return nil
}

// GetTeams retrieves all teams from the database
func (c *Connection) GetTeams() ([]models.Team, error) {
	const query = "SELECT id, team_name, created_at FROM teams"

	rows, err := c.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []models.Team
	for rows.Next() {
		var team models.Team
		if err := rows.Scan(&team.ID, &team.TeamName, &team.CreatedAt); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return teams, nil
}

// GetTeamByID retrieves a single team by ID with its members
func (c *Connection) GetTeamByID(teamID int) (*models.Team, error) {
	const query = "SELECT id, team_name, created_at FROM teams WHERE id = $1"

	var team models.Team
	err := c.DB.QueryRow(query, teamID).Scan(&team.ID, &team.TeamName, &team.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Get team members
	const membersQuery = `
		SELECT u.id, u.name, u.is_active
		FROM users u
		JOIN team_users tu ON u.id = tu.user_id
		WHERE tu.team_id = $1
	`

	rows, err := c.DB.Query(membersQuery, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.User
	for rows.Next() {
		var user models.User
		var isActive bool
		if err := rows.Scan(&user.ID, &user.Name, &isActive); err != nil {
			return nil, err
		}
		members = append(members, user)
	}

	team.TeamUsers = members

	return &team, nil
}
