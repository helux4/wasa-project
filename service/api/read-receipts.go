package api

import (
	"encoding/json"
	"net/http"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

type ReadReceiptRequest struct {
	UserID uint64 `json:"user_id"`
}

// markAsRead segna un messaggio come letto dall'utente
func (rt *_router) markAsRead(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	_, userID, ok := rt.checkMember(w, r, ps)
	if !ok {
		return
	}
	msgID, err := pathID(ps, "msg_id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var req ReadReceiptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if req.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	if err := rt.db.MarkAsRead(msgID, userID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
