package api

import (
	"encoding/json"
	"net/http"
	"unicode/utf8"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

type LoginRequest struct {
	Username string `json:"username"`
}

// doLogin restituisce l'utente con quel nome, creandolo se non esiste ancora
func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if n := utf8.RuneCountInString(req.Username); n < 3 || n > 16 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	user, err := rt.db.LoginUser(req.Username)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}
