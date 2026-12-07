package database

import (
	"database/sql"
	"errors"
)

var ErrNotGroup = errors.New("la conversazione non è un gruppo")

type Conversation struct {
	ID              uint64 `json:"id"`
	Name            string `json:"name"`
	IsGroup         bool   `json:"is_group"`
	PhotoURL        string `json:"photo_url"`
	UnreadCount     int    `json:"unread_count"`
	LastMessage     string `json:"last_message"`
	LastMessageTime string `json:"last_message_time"`
	Members         []User `json:"members"`
}

// CreateConversation crea un nuovo gruppo o una chat diretta tra utenti
func (db *appdbimpl) CreateConversation(name string, isGroup bool, memberIDs []uint64) (Conversation, error) {
	var conv Conversation

	// se la chat diretta esiste già la riusiamo
	if !isGroup && len(memberIDs) == 2 {
		var existing uint64
		err := db.c.QueryRow(`
			SELECT c.id FROM conversations c
			JOIN members a ON a.conversation_id = c.id AND a.user_id = ?
			JOIN members b ON b.conversation_id = c.id AND b.user_id = ?
			WHERE c.is_group = 0 LIMIT 1`, memberIDs[0], memberIDs[1]).Scan(&existing)
		if err == nil {
			return Conversation{ID: existing}, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return conv, err
		}
	}

	tx, err := db.c.Begin()
	if err != nil {
		return conv, err
	}
	defer tx.Rollback()

	res, err := tx.Exec("INSERT INTO conversations (name, is_group, photo_url) VALUES (?, ?, '')", name, isGroup)
	if err != nil {
		return conv, err
	}

	convID, err := res.LastInsertId()
	if err != nil {
		return conv, err
	}

	stmt, err := tx.Prepare("INSERT INTO members (conversation_id, user_id) VALUES (?, ?)")
	if err != nil {
		return conv, err
	}
	defer stmt.Close()

	for _, userID := range memberIDs {
		_, err = stmt.Exec(convID, userID)
		if err != nil {
			return conv, err
		}
	}

	if err := tx.Commit(); err != nil {
		return conv, err
	}

	conv.ID = uint64(convID)
	conv.Name = name
	conv.IsGroup = isGroup
	return conv, nil
}

func (db *appdbimpl) getMembers(conversationID uint64) ([]User, error) {
	rows, err := db.c.Query(`
		SELECT u.id, u.username, u.photo_url
		FROM members m JOIN users u ON u.id = m.user_id
		WHERE m.conversation_id = ?
		ORDER BY u.username`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.PhotoURL); err != nil {
			return nil, err
		}
		members = append(members, u)
	}
	return members, rows.Err()
}

// GetConversationsForUser recupera le chat a cui partecipa un utente.
// Nelle chat dirette nome e foto sono quelli dell'altro utente.
func (db *appdbimpl) GetConversationsForUser(userID uint64) ([]Conversation, error) {
	rows, err := db.c.Query(`
		SELECT c.id, c.name, c.is_group, c.photo_url
		FROM conversations c
		INNER JOIN members m ON c.id = m.conversation_id
		WHERE m.user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	conversations := []Conversation{}
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.Name, &c.IsGroup, &c.PhotoURL); err != nil {
			return nil, err
		}
		conversations = append(conversations, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	for i := range conversations {
		c := &conversations[i]

		c.Members, err = db.getMembers(c.ID)
		if err != nil {
			return nil, err
		}
		if !c.IsGroup {
			for _, m := range c.Members {
				if m.ID != userID {
					c.Name = m.Username
					c.PhotoURL = m.PhotoURL
				}
			}
		}

		err = db.c.QueryRow(`
			SELECT COUNT(*) FROM messages m
			WHERE m.conversation_id = ? AND m.sender_id != ?
			AND NOT EXISTS (SELECT 1 FROM read_receipts r WHERE r.message_id = m.id AND r.user_id = ?)`,
			c.ID, userID, userID).Scan(&c.UnreadCount)
		if err != nil {
			return nil, err
		}

		var text, image string
		var ts sql.NullString
		err = db.c.QueryRow(`
			SELECT text, image_url, timestamp FROM messages
			WHERE conversation_id = ? ORDER BY timestamp DESC, id DESC LIMIT 1`, c.ID).Scan(&text, &image, &ts)
		if err == nil {
			c.LastMessage = text
			if text == "" && image != "" {
				c.LastMessage = "Immagine"
			}
			c.LastMessageTime = ts.String
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}

	return conversations, nil
}

func (db *appdbimpl) IsMember(conversationID uint64, userID uint64) (bool, error) {
	var n int
	err := db.c.QueryRow("SELECT COUNT(*) FROM members WHERE conversation_id = ? AND user_id = ?", conversationID, userID).Scan(&n)
	return n > 0, err
}

func (db *appdbimpl) SetGroupName(conversationID uint64, name string) error {
	_, err := db.c.Exec("UPDATE conversations SET name = ? WHERE id = ? AND is_group = 1", name, conversationID)
	return err
}

func (db *appdbimpl) SetGroupPhoto(conversationID uint64, photoURL string) error {
	_, err := db.c.Exec("UPDATE conversations SET photo_url = ? WHERE id = ? AND is_group = 1", photoURL, conversationID)
	return err
}

// AddMembers aggiunge utenti a un gruppo; chi è già dentro o non esiste viene ignorato
func (db *appdbimpl) AddMembers(conversationID uint64, userIDs []uint64) error {
	var isGroup bool
	err := db.c.QueryRow("SELECT is_group FROM conversations WHERE id = ?", conversationID).Scan(&isGroup)
	if err != nil {
		return err
	}
	if !isGroup {
		return ErrNotGroup
	}
	for _, id := range userIDs {
		_, err = db.c.Exec(`
			INSERT OR IGNORE INTO members (conversation_id, user_id)
			SELECT ?, id FROM users WHERE id = ?`, conversationID, id)
		if err != nil {
			return err
		}
	}
	return nil
}

func (db *appdbimpl) LeaveConversation(conversationID uint64, userID uint64) error {
	_, err := db.c.Exec(`
		DELETE FROM members WHERE conversation_id = ? AND user_id = ?
		AND conversation_id IN (SELECT id FROM conversations WHERE is_group = 1)`, conversationID, userID)
	return err
}