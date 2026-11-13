package router

import (
	"linkspan/admin/internal/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, userHandler *handler.UserHandler, groupHandler *handler.GroupHandler, shortLinkHandler *handler.ShortLinkHandler, recycleBinHandler *handler.RecycleBinHandler, requireLogin gin.HandlerFunc) {
	adminGroup := r.Group("/api/short-link/admin/v1")

	adminGroup.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"module": "admin",
			"status": "ok",
		})
	})

	adminGroup.GET("/user/:username", userHandler.GetUserByUsername)

	adminGroup.GET("/user/has-username", userHandler.HasUsername)

	adminGroup.POST("/user", userHandler.Register)

	adminGroup.PUT("/user", requireLogin, userHandler.Update)

	adminGroup.POST("/user/login", userHandler.Login)

	adminGroup.GET("/user/check-login", userHandler.CheckLogin)

	adminGroup.DELETE("/user/logout", userHandler.Logout)

	adminGroup.POST("/group", requireLogin, groupHandler.Save)

	adminGroup.GET("/group", requireLogin, groupHandler.List)

	adminGroup.PUT("/group", requireLogin, groupHandler.UpdateName)

	adminGroup.DELETE("/group", requireLogin, groupHandler.Delete)

	adminGroup.POST("/group/sort", requireLogin, groupHandler.Sort)

	adminGroup.POST("/create", requireLogin, shortLinkHandler.Create)

	adminGroup.GET("/page", requireLogin, shortLinkHandler.Page)
	adminGroup.POST("/update", requireLogin, shortLinkHandler.Update)
	adminGroup.GET("/title", requireLogin, shortLinkHandler.GetTitleByUrl)
	adminGroup.POST("/recycle-bin/save", requireLogin, recycleBinHandler.Save)
	adminGroup.GET("/recycle-bin/page", requireLogin, recycleBinHandler.Page)
	adminGroup.POST("/recycle-bin/recover", requireLogin, recycleBinHandler.Recover)
	adminGroup.POST("/recycle-bin/remove", requireLogin, recycleBinHandler.Remove)
}
