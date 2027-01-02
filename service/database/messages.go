package database

import "time"

type Reaction struct {
	UserID   uint64 `json:"user_id"`
	Username string `json:"username"`
	Emoji    string `json:"emoji"`
}

type Message struct {
	ID             uint64     `json:"id"`
	ConversationID uint64     `json:"conversation_id"`
	SenderID       uint64     `json:"sender_id"`
	SenderName     string     `json:"sender_name"`
	Text           string     `json:"text"`
	ImageURL       string     `json:"image_url"`
	ReplyToID      uint64     `json:"reply_to_id"`
	IsForwarded    bool       `json:"is_forwarded"`
	Timestamp      time.Time  `json:"timestamp"`
	ReadBy         []uint64   `json:"read_by"`
	Status         string     `json:"status"`
	Reactions      []Reaction `json:"reactions"`
}

func (db *appdbimpl) SendMessage(msg Message) (Message, error) {
	res, err := db.c.Exec(
		"INSERT INTO messages (conversation_id, sender_id, text, image_url, reply_to_id, is_forwarded) VALUES (?, ?, ?, ?, ?, ?)",
		msg.ConversationID, msg.SenderID, msg.Text, msg.ImageURL, msg.ReplyToID, msg.IsForwarded,
	)
	if err != nil {
		return msg, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return msg, err
	}
	msg.ID = uint64(id)
	return msg, nil
}

func (db *appdbimpl) GetMessages(conversationID uint64) ([]Message, error) {
	rows, err := db.c.Query(`
		SELECT m.id, m.conversation_id, m.sender_id, u.username, m.text, m.image_url, m.reply_to_id, m.is_forwarded, m.timestamp
		FROM messages m JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = ?
		ORDER BY m.timestamp ASC, m.id ASC`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := []Message{}
	index := map[uint64]int{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.SenderName, &m.Text, &m.ImageURL, &m.ReplyToID, &m.IsForwarded, &m.Timestamp); err != nil {
			return nil, err
		}
		m.ReadBy = []uint64{}
		m.Reactions = []Reaction{}
		m.Status = "sent"
		index[m.ID] = len(msgs)
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	members, err := db.getMembers(conversationID)
	if err != nil {
		return nil, err
	}
	isMember := map[uint64]bool{}
	for _, m := range members {
		isMember[m.ID] = true
	}

	reads, err := db.c.Query(`
		SELECT r.message_id, r.user_id FROM read_receipts r
		JOIN messages m ON m.id = r.message_id
		WHERE m.conversation_id = ? AND r.user_id != m.sender_id`, conversationID)
	if err != nil {
		return nil, err
	}
	defer reads.Close()
	for reads.Next() {
		var msgID, userID uint64
		if err := reads.Scan(&msgID, &userID); err != nil {
			return nil, err
		}
		if i, ok := index[msgID]; ok && isMember[userID] {
			msgs[i].ReadBy = append(msgs[i].ReadBy, userID)
		}
	}
	reads.Close()

	received := make([]int, len(msgs))
	deliveries, err := db.c.Query(`
		SELECT d.message_id, d.user_id FROM deliveries d
		JOIN messages m ON m.id = d.message_id
		WHERE m.conversation_id = ? AND d.user_id != m.sender_id`, conversationID)
	if err != nil {
		return nil, err
	}
	defer deliveries.Close()
	for deliveries.Next() {
		var msgID, userID uint64
		if err := deliveries.Scan(&msgID, &userID); err != nil {
			return nil, err
		}
		if i, ok := index[msgID]; ok && isMember[userID] {
			received[i]++
		}
	}
	if err := deliveries.Err(); err != nil {
		return nil, err
	}
	deliveries.Close()

	reacts, err := db.c.Query(`
		SELECT r.message_id, r.user_id, u.username, r.emoji FROM reactions r
		JOIN users u ON u.id = r.user_id
		JOIN messages m ON m.id = r.message_id
		WHERE m.conversation_id = ?
		ORDER BY u.username`, conversationID)
	if err != nil {
		return nil, err
	}
	defer reacts.Close()
	for reacts.Next() {
		var msgID uint64
		var r Reaction
		if err := reacts.Scan(&msgID, &r.UserID, &r.Username, &r.Emoji); err != nil {
			return nil, err
		}
		if i, ok := index[msgID]; ok {
			msgs[i].Reactions = append(msgs[i].Reactions, r)
		}
	}
	reacts.Close()

	for i := range msgs {
		needed := 0
		for id := range isMember {
			if id != msgs[i].SenderID {
				needed++
			}
		}
		if needed > 0 && len(msgs[i].ReadBy) >= needed {
			msgs[i].Status = "read"
		} else if needed > 0 && received[i] >= needed {
			msgs[i].Status = "received"
		}
	}

	return msgs, nil
}

func (db *appdbimpl) AddReaction(msgID uint64, userID uint64, emoji string) error {
	_, err := db.c.Exec("INSERT OR REPLACE INTO reactions (message_id, user_id, emoji) VALUES (?, ?, ?)", msgID, userID, emoji)
	return err
}

func (db *appdbimpl) RemoveReaction(msgID uint64, userID uint64) error {
	_, err := db.c.Exec("DELETE FROM reactions WHERE message_id = ? AND user_id = ?", msgID, userID)
	return err
}

func (db *appdbimpl) MarkAsRead(msgID uint64, userID uint64) error {
	_, err := db.c.Exec(`
		INSERT OR IGNORE INTO read_receipts (message_id, user_id)
		SELECT m.id, ? FROM messages m
		JOIN members mem ON mem.conversation_id = m.conversation_id AND mem.user_id = ?
		WHERE m.id = ? AND m.sender_id != ?`, userID, userID, msgID, userID)
	return err
}

func (db *appdbimpl) MarkAsReceived(userID uint64) error {
	_, err := db.c.Exec(`
		INSERT OR IGNORE INTO deliveries (message_id, user_id)
		SELECT m.id, mem.user_id FROM messages m
		JOIN members mem ON mem.conversation_id = m.conversation_id
		WHERE mem.user_id = ? AND m.sender_id != ?
		AND NOT EXISTS (SELECT 1 FROM deliveries d WHERE d.message_id = m.id AND d.user_id = mem.user_id)`, userID, userID)
	return err
}

func (db *appdbimpl) GetMessage(conversationID uint64, msgID uint64) (Message, error) {
	var m Message
	err := db.c.QueryRow(`
		SELECT id, conversation_id, sender_id, text, image_url FROM messages
		WHERE id = ? AND conversation_id = ?`, msgID, conversationID).
		Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Text, &m.ImageURL)
	return m, err
}

func (db *appdbimpl) DeleteMessage(conversationID uint64, msgID uint64, userID uint64) (bool, error) {
	res, err := db.c.Exec("DELETE FROM messages WHERE id = ? AND conversation_id = ? AND sender_id = ?", msgID, conversationID, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 0 {
		return false, err
	}
	if _, err := db.c.Exec("DELETE FROM reactions WHERE message_id = ?", msgID); err != nil {
		return true, err
	}
	if _, err := db.c.Exec("DELETE FROM deliveries WHERE message_id = ?", msgID); err != nil {
		return true, err
	}
	_, err = db.c.Exec("DELETE FROM read_receipts WHERE message_id = ?", msgID)
	return true, err
}
