package api

import (
	"net/http"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) getUsers(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	if _, err := rt.authUserID(r); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	users, err := rt.db.GetUsers()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, users)
}
