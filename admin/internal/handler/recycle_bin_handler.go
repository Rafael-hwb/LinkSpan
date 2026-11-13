package handler

import (
	"net/http"

	"linkspan/admin/internal/dto/req"
	"linkspan/admin/internal/service"
	"linkspan/internal/common/convention/exception"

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

	reply, err := h.service.Save(c.Request.Context(), request)
	if err != nil {
		_ = c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, reply)
}

func (h *RecycleBinHandler) Page(c *gin.Context) {
	var request req.RecycleBinPageReq
	if err := c.ShouldBindQuery(&request); err != nil {
		_ = c.Error(exception.FromBindError(err))
		c.Abort()
		return
	}
	reply, err := h.service.Page(c.Request.Context(), request)
	if err != nil {
		_ = c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, reply)
}

func (h *RecycleBinHandler) Recover(c *gin.Context) {
	var request req.RecycleBinRecoverReq
	if err := c.ShouldBindJSON(&request); err != nil {
		_ = c.Error(exception.FromBindError(err))
		c.Abort()
		return
	}

	reply, err := h.service.Recover(c.Request.Context(), request)
	if err != nil {
		_ = c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, reply)
}

func (h *RecycleBinHandler) Remove(c *gin.Context) {
	var request req.RecycleBinRemoveReq
	if err := c.ShouldBindJSON(&request); err != nil {
		_ = c.Error(exception.FromBindError(err))
		c.Abort()
		return
	}

	reply, err := h.service.Remove(c.Request.Context(), request)
	if err != nil {
		_ = c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, reply)
}
