package api

import (
	"net/http"
)

// Handler returns an instance of httprouter.Router that handle APIs registered here
func (rt *_router) Handler() http.Handler {
	// le richieste preliminari (OPTIONS) del browser le gestisce il CORS in cmd/webapi/cors.go
	rt.router.POST("/session", rt.wrap(rt.doLogin))

	rt.router.GET("/users", rt.wrap(rt.getUsers))
	rt.router.PUT("/users/:id/username", rt.wrap(rt.setMyUserName))
	rt.router.PUT("/users/:id/photo", rt.wrap(rt.setMyPhoto))

	rt.router.GET("/conversations", rt.wrap(rt.getMyConversations))
	rt.router.POST("/conversations", rt.wrap(rt.createConversation))
	rt.router.PUT("/conversations/:id/name", rt.wrap(rt.setGroupName))
	rt.router.PUT("/conversations/:id/photo", rt.wrap(rt.setGroupPhoto))
	rt.router.POST("/conversations/:id/members", rt.wrap(rt.addToGroup))
	rt.router.DELETE("/conversations/:id/members/:user_id", rt.wrap(rt.leaveGroup))

	rt.router.GET("/conversations/:id/messages", rt.wrap(rt.getConversation))
	rt.router.POST("/conversations/:id/messages", rt.wrap(rt.sendMessage))
	rt.router.DELETE("/conversations/:id/messages/:msg_id", rt.wrap(rt.deleteMessage))
	rt.router.POST("/conversations/:id/messages/:msg_id/forward", rt.wrap(rt.forwardMessage))
	rt.router.PUT("/conversations/:id/messages/:msg_id/reactions", rt.wrap(rt.commentMessage))
	rt.router.DELETE("/conversations/:id/messages/:msg_id/reactions", rt.wrap(rt.uncommentMessage))
	rt.router.POST("/conversations/:id/messages/:msg_id/read", rt.wrap(rt.markAsRead))

	// Special routes
	rt.router.GET("/liveness", rt.liveness)

	return rt.router
}
