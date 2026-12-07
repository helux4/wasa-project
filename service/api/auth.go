package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

var errUnknownUser = errors.New("utente inesistente")

// authUserID legge l'id dell'utente dall'header Authorization (senza "Bearer")
// e controlla che esista ancora: un id rimasto nel browser dopo aver
// ricreato il database non deve valere come login
func (rt *_router) authUserID(r *http.Request) (uint64, error) {
	id, err := strconv.ParseUint(r.Header.Get("Authorization"), 10, 64)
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

// pathID legge un parametro numerico dall'URL, ad esempio pathID(ps, "id")
func pathID(ps httprouter.Params, name string) (uint64, error) {
	return strconv.ParseUint(ps.ByName(name), 10, 64)
}

// writeJSON manda una risposta JSON con lo stato indicato
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// checkMember fa i controlli comuni alle operazioni su una conversazione:
// id valido nell'URL, utente autenticato e ancora membro della conversazione.
// Se un controllo fallisce scrive già la risposta di errore e restituisce ok = false.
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
