package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"unicode/utf8"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/helux4/wasa-project/service/database"
	"github.com/julienschmidt/httprouter"
)

// checkSelf controlla che l'id nell'URL sia quello dell'utente loggato:
// si può modificare solo il proprio profilo
func (rt *_router) checkSelf(w http.ResponseWriter, r *http.Request, ps httprouter.Params) (uint64, bool) {
	id, err := pathID(ps, "id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return 0, false
	}
	userID, err := rt.authUserID(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return 0, false
	}
	if userID != id {
		w.WriteHeader(http.StatusForbidden)
		return 0, false
	}
	return id, true
}

func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	id, ok := rt.checkSelf(w, r, ps)
	if !ok {
		return
	}

	var req struct {
		Username string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if n := utf8.RuneCountInString(req.Username); n < 3 || n > 16 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := rt.db.SetUsername(id, req.Username)
	if errors.Is(err, database.ErrUsernameTaken) {
		w.WriteHeader(http.StatusConflict)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt *_router) setMyPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	id, ok := rt.checkSelf(w, r, ps)
	if !ok {
		return
	}

	var req struct {
		PhotoURL string `json:"photo_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := rt.db.SetUserPhoto(id, req.PhotoURL); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
