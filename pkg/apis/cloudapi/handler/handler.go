// Package handler ...
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"bk.tencent.com/golang-demo/pkg/apis/cloudapi/serializer"
	"bk.tencent.com/golang-demo/pkg/infras/cloudapi/cmsi"
	"bk.tencent.com/golang-demo/pkg/utils/ginx"
)

// SendEmail ...
//
//	@Summary	发送邮件
//	@Tags		cloud-api
//	@Param		body	body		serializer.SendEmailRequest	true	"邮件配置"
//	@Success	201		{object}	ginx.Response{data=nil}
//	@Router		/api/emails [post]
func SendEmail(c *gin.Context) {
	var req serializer.SendEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginx.SetErrResp(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := req.Validate(c); err != nil {
		ginx.SetErrResp(c, http.StatusBadRequest, err.Error())
		return
	}

	client, err := cmsi.New()
	if err != nil {
		ginx.SetErrResp(c, http.StatusInternalServerError, "cmsi client init failed: "+err.Error())
		return
	}
	if _, err = client.SendMail(c.Request.Context(), req.Receiver, req.Title, req.Content); err != nil {
		ginx.SetErrResp(c, http.StatusInternalServerError, "call cmsi api failed: "+err.Error())
		return
	}

	ginx.SetResp(c, http.StatusCreated, nil)
}
