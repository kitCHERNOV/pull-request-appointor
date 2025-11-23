package postgres

import (
	"errors"
	_ "github.com/lib/pq"
	"pr-manager/internal/models"
)

func (c *Connection) AddUser(newUser models.User) error {
	const query = "INSERT INTO users (id, name) VALUES ($1, $2)"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(newUser.ID, newUser.Name) // is_active по умолчанию true
	if err != nil {
		return err
	}

	return nil
}

func (c *Connection) UpdateUser(user models.User) error {
	const query = "UPDATE users SET name = $1, is_active = $2 WHERE id = $3"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(user.Name, user.IsActive(), user.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}

func (c *Connection) DeleteUser(userID int) error {
	const query = "DELETE FROM users WHERE id = $1"

	stmt, err := c.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}
