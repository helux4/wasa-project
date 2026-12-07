package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/helux4/wasa-project/service/database"
	"github.com/julienschmidt/httprouter"
)

// deleteMessage: si possono cancellare solo i propri messaggi
func (rt *_router) deleteMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	convID, userID, ok := rt.checkMember(w, r, ps)
	if !ok {
		return
	}
	msgID, err := pathID(ps, "msg_id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	deleted, err := rt.db.DeleteMessage(convID, msgID, userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !deleted {
		// non esiste o non è suo
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// forwardMessage copia un messaggio in un'altra conversazione, segnandolo come inoltrato.
// Bisogna far parte di entrambe le conversazioni.
func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	convID, userID, ok := rt.checkMember(w, r, ps)
	if !ok {
		return
	}
	msgID, err := pathID(ps, "msg_id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var req struct {
		ConversationID uint64 `json:"conversation_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	member, err := rt.db.IsMember(req.ConversationID, userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !member {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	original, err := rt.db.GetMessage(convID, msgID)
	if errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	msg, err := rt.db.SendMessage(database.Message{
		ConversationID: req.ConversationID,
		SenderID:       userID,
		Text:           original.Text,
		ImageURL:       original.ImageURL,
		IsForwarded:    true,
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, msg)
}
