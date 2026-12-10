package api

import (
	"net/http"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	convID, _, ok := rt.checkMember(w, r, ps)
	if !ok {
		return
	}

	messages, err := rt.db.GetMessages(convID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, messages)
}
