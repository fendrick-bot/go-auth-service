package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func PageRoutes(router *gin.Engine) {
	router.Static("/static", "./internal/static")
	router.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.tmpl", gin.H{
			"Title": "Login - Go Auth Service",
			"Flash": c.Query("msg"), // example: pass ?msg=Invalid+login
		})
	})
}
