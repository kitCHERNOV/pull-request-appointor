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

// GetUsers retrieves all users from the database
func (c *Connection) GetUsers() ([]models.User, error) {
	const query = "SELECT id, name, is_active FROM users"

	rows, err := c.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		var isActive bool
		if err := rows.Scan(&user.ID, &user.Name, &isActive); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// GetUserByID retrieves a single user by ID
func (c *Connection) GetUserByID(userID int) (*models.User, error) {
	const query = "SELECT id, name, is_active FROM users WHERE id = $1"

	var user models.User
	var isActive bool
	err := c.DB.QueryRow(query, userID).Scan(&user.ID, &user.Name, &isActive)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
