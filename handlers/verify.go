package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type VerifyHandler struct {
	verifyToken string
}

func NewVerifyHandler(verifyToken string) *VerifyHandler {
	return &VerifyHandler{verifyToken: verifyToken}
}

// Handle responds to Meta's webhook verification challenge.
func (h *VerifyHandler) Handle(c *gin.Context) {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	if mode == "subscribe" && token == h.verifyToken {
		c.String(http.StatusOK, challenge)
		return
	}

	c.Status(http.StatusForbidden)
}
