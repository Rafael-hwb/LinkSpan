package handler

import (
	"net/http"

	"linkspan/internal/common/convention/exception"
	"linkspan/internal/common/convention/result"
	"linkspan/project/internal/dto/req"
	"linkspan/project/internal/service"

	"github.com/gin-gonic/gin"
)

type UrlTitleHandler struct {
	service *service.UrlTitleService
}

func NewUrlTitleHandler(s *service.UrlTitleService) *UrlTitleHandler {
	return &UrlTitleHandler{service: s}
}

func (h *UrlTitleHandler) GetTitleByUrl(c *gin.Context) {
	var request req.UrlTitleReq
	if err := c.ShouldBindQuery(&request); err != nil {
		_ = c.Error(exception.FromBindError(err))
		c.Abort()
		return
	}

	title, err := h.service.GetTitleByUrl(c.Request.Context(), request.URL)
	if err != nil {
		_ = c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, result.Success(title))
}
