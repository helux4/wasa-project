package api

import (
	"encoding/json"
	"net/http"
	"unicode/utf8"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

type LoginRequest struct {
	Name string `json:"name"`
}

type LoginResponse struct {
	Identifier uint64 `json:"identifier"`
}

func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if n := utf8.RuneCountInString(req.Name); n < 3 || n > 16 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	user, err := rt.db.LoginUser(req.Name)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, LoginResponse{Identifier: user.ID})
}
