package postgres

import (
	"errors"
	"pr-manager/internal/models"

	_ "github.com/lib/pq"
)

func (c *Connection) AddTeam(newTeam models.Team) error {
	const query = "INSERT INTO teams (team_name) VALUES ($1)"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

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
