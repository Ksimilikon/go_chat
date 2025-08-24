package controllers

import (
	"go_demo/internal/global"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func checkOrigin(r *http.Request) bool {
	allowedOrigins := map[string]bool{
		"http://localhost:5173": true,
	}
	origin := r.Header.Get("Origin")
	return allowedOrigins[origin]
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return checkOrigin(r)
	},
}

func WebsocketMessages(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		global.Logger.Error("WebsocketController.WebsocketMessages:: %s", err.Error())
		return
	}
	defer conn.Close()

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			global.Logger.Error("WebsocketMessages: %s", err.Error())
			break
		}
		err = conn.WriteMessage(messageType, message)
		if err != nil {
			global.Logger.Error("WebsocketMessages: %s", err.Error())
			break
		}

	}
}
