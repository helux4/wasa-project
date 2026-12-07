package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

type ReactionRequest struct {
	UserID uint64 `json:"user_id"`
	Emoji  string `json:"emoji"`
}

// commentMessage mette (o sostituisce) la reazione dell'utente a un messaggio: una sola per utente
func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	_, userID, ok := rt.checkMember(w, r, ps)
	if !ok {
		return
	}
	msgID, err := pathID(ps, "msg_id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var req ReactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Emoji == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if req.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	if err := rt.db.AddReaction(msgID, userID, req.Emoji); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// uncommentMessage toglie la propria reazione
func (rt *_router) uncommentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	_, userID, ok := rt.checkMember(w, r, ps)
	if !ok {
		return
	}
	msgID, err := pathID(ps, "msg_id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	target, err := strconv.ParseUint(r.URL.Query().Get("user_id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if target != userID {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	if err := rt.db.RemoveReaction(msgID, userID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
