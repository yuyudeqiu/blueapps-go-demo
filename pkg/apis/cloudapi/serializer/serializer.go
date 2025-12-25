// Package serializer ...
package serializer

import (
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"

	"bk.tencent.com/golang-demo/pkg/i18n"
	"bk.tencent.com/golang-demo/pkg/utils/ginx"
)

// SendEmailRequest ...
type SendEmailRequest struct {
	Receiver string `json:"receiver" binding:"required"`
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content" binding:"required"`
}

// Validate ...
func (r *SendEmailRequest) Validate(c *gin.Context) error {
	if r.Receiver != ginx.GetUserID(c) {
		return errors.New(i18n.T(c.Request.Context(), "can only send emails to yourself currently"))
	}
	return nil
}
