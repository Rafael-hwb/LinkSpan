package router

import (
	"net/http"

	"linkspan/project/internal/handler"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, shortLinkHandler *handler.ShortLinkHandler, urlTitleHandler *handler.UrlTitleHandler, recycleBinHandler *handler.RecycleBinHandler) {
	projectGroup := r.Group("/api/short-link/v1")

	projectGroup.GET("health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"module": "project",
			"status": "ok",
		})
	})
	projectGroup.POST("/create", shortLinkHandler.Create)

	projectGroup.GET("/page", shortLinkHandler.Page)

	projectGroup.POST("/update", shortLinkHandler.Update)

	projectGroup.GET("/title", urlTitleHandler.GetTitleByUrl)

	projectGroup.POST("/recycle-bin/save", recycleBinHandler.Save)

	projectGroup.GET("/recycle-bin/page", recycleBinHandler.Page)

	projectGroup.POST("/recycle-bin/recover", recycleBinHandler.Recover)
	projectGroup.POST("/recycle-bin/remove", recycleBinHandler.Remove)

	r.GET("/page/notfound", shortLinkHandler.NotFound)
	r.NoRoute(shortLinkHandler.RestoreURL)
}
