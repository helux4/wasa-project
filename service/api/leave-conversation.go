package api

import (
	"net/http"

	"github.com/helux4/wasa-project/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	convID, err := pathID(ps, "id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	targetID, err := pathID(ps, "user_id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	userID, err := rt.authUserID(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	// ognuno può togliere solo se stesso
	if userID != targetID {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	if err := rt.db.LeaveConversation(convID, userID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
