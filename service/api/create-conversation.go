package api

import (
	"encoding/json"
	"net/http"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

type CreateConversationRequest struct {
	Name    string   `json:"name"`
	IsGroup bool     `json:"is_group"`
	Members []uint64 `json:"members"`
}

func (rt *_router) createConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	userID, err := rt.authUserID(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var req CreateConversationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Members) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	included := false
	for _, id := range req.Members {
		if id == userID {
			included = true
		}
	}
	if !included {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	conv, err := rt.db.CreateConversation(req.Name, req.IsGroup, req.Members)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, conv)
}
