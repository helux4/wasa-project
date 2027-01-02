package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
)

var errUnknownUser = errors.New("utente inesistente")

func (rt *_router) authUserID(r *http.Request) (uint64, error) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	id, err := strconv.ParseUint(token, 10, 64)
	if err != nil {
		return 0, err
	}
	exists, err := rt.db.UserExists(id)
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, errUnknownUser
	}
	return id, nil
}

func pathID(ps httprouter.Params, name string) (uint64, error) {
	return strconv.ParseUint(ps.ByName(name), 10, 64)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (rt *_router) checkMember(w http.ResponseWriter, r *http.Request, ps httprouter.Params) (convID uint64, userID uint64, ok bool) {
	convID, err := pathID(ps, "id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return 0, 0, false
	}
	userID, err = rt.authUserID(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return 0, 0, false
	}
	member, err := rt.db.IsMember(convID, userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return 0, 0, false
	}
	if !member {
		w.WriteHeader(http.StatusForbidden)
		return 0, 0, false
	}
	return convID, userID, true
}
