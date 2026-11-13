package handler

import (
	"linkspan/internal/common/convention/exception"
	"linkspan/internal/common/convention/result"
	"linkspan/project/internal/dto/req"
	"linkspan/project/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RecycleBinHandler struct {
	service *service.RecycleBinService
}

func NewRecycleBinHandler(s *service.RecycleBinService) *RecycleBinHandler {
	return &RecycleBinHandler{service: s}
}

func (h *RecycleBinHandler) Save(c *gin.Context) {
	var request req.RecycleBinSaveReq
	if err := c.ShouldBindJSON(&request); err != nil {
		_ = c.Error(exception.FromBindError(err))
		c.Abort()
		return
	}

	if err := h.service.Save(c.Request.Context(), request); err != nil {
		_ = c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, result.Success[any](nil))
}

func (h *RecycleBinHandler) Page(c *gin.Context) {
	var request req.RecycleBinPageReq
	if err := c.ShouldBindQuery(&request); err != nil {
		_ = c.Error(exception.FromBindError(err))
		c.Abort()
		return
	}

	response, err := h.service.Page(c.Request.Context(), request)
	if err != nil {
		_ = c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, result.Success(response))
}

func (h *RecycleBinHandler) Recover(c *gin.Context) {
	var request req.RecycleBinRecoverReq
	if err := c.ShouldBindJSON(&request); err != nil {
		_ = c.Error(exception.FromBindError(err))
		c.Abort()
		return
	}

	if err := h.service.Recover(c.Request.Context(), request); err != nil {
		_ = c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, result.Success[any](nil))
}

func (h *RecycleBinHandler) Remove(c *gin.Context) {
	var request req.RecycleBinRemoveReq
	if err := c.ShouldBindJSON(&request); err != nil {
		_ = c.Error(exception.FromBindError(err))
		c.Abort()
		return
	}

	if err := h.service.Remove(c.Request.Context(), request); err != nil {
		_ = c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, result.Success[any](nil))
}
