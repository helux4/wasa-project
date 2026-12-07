package database

import (
	"database/sql"
	"errors"
	"strings"
)

var ErrUsernameTaken = errors.New("username already taken")

func (db *appdbimpl) LoginUser(username string) (User, error) {
	var user User

	// 1. Cerca se l'utente esiste già
	err := db.c.QueryRow("SELECT id, username, photo_url FROM users WHERE username = ?", username).
		Scan(&user.ID, &user.Username, &user.PhotoURL)

	if err == nil {
		return user, nil
	}

	// 2. Se non esiste, crealo
	if errors.Is(err, sql.ErrNoRows) {
		res, err := db.c.Exec("INSERT INTO users (username, photo_url) VALUES (?, '')", username)
		if err != nil {
			return user, err
		}

		lastID, err := res.LastInsertId()
		if err != nil {
			return user, err
		}

		user.ID = uint64(lastID)
		user.Username = username
		user.PhotoURL = ""
		return user, nil
	}

	return user, err
}

func (db *appdbimpl) SetUsername(id uint64, username string) error {
	_, err := db.c.Exec("UPDATE users SET username = ? WHERE id = ?", username, id)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return ErrUsernameTaken
	}
	return err
}

func (db *appdbimpl) SetUserPhoto(id uint64, photoURL string) error {
	_, err := db.c.Exec("UPDATE users SET photo_url = ? WHERE id = ?", photoURL, id)
	return err
}

func (db *appdbimpl) GetUsers() ([]User, error) {
	rows, err := db.c.Query("SELECT id, username, photo_url FROM users ORDER BY username")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.PhotoURL); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (db *appdbimpl) UserExists(id uint64) (bool, error) {
	var n int
	err := db.c.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", id).Scan(&n)
	return n > 0, err
}
