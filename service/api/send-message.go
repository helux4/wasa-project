package api

import (
	"encoding/json"
	"net/http"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/helux4/wasa-project/service/database"
	"github.com/julienschmidt/httprouter"
)

type SendMessageRequest struct {
	SenderID    uint64 `json:"sender_id"`
	Text        string `json:"text"`
	ImageURL    string `json:"image_url"`
	ReplyToID   uint64 `json:"reply_to_id"`
	IsForwarded bool   `json:"is_forwarded"`
}

func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	convID, userID, ok := rt.checkMember(w, r, ps)
	if !ok {
		return
	}

	var req SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Text == "" && req.ImageURL == "") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	// si scrive solo a nome proprio
	if req.SenderID != userID {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	msg, err := rt.db.SendMessage(database.Message{
		ConversationID: convID,
		SenderID:       userID,
		Text:           req.Text,
		ImageURL:       req.ImageURL,
		ReplyToID:      req.ReplyToID,
		IsForwarded:    req.IsForwarded,
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, msg)
}
