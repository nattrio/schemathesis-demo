package todo

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func MethodMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method

		var allowedMethods string
		switch {
		case path == "/todos":
			allowedMethods = "GET, POST"
		case strings.HasPrefix(path, "/todos/"):
			allowedMethods = "GET, PUT, DELETE"
		}

		if allowedMethods != "" && method == "OPTIONS" {
			c.Header("Allow", allowedMethods)
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		if allowedMethods == "" {
			c.Next()
			return
		}

		switch path {
		case "/todos":
			if method != "GET" && method != "POST" {
				c.Header("Allow", allowedMethods)
				c.AbortWithStatus(http.StatusMethodNotAllowed)
				return
			}
		case "/todos/", "/todos/0", "/todos/1", "/todos/2", "/todos/3", "/todos/4",
			"/todos/5", "/todos/6", "/todos/7", "/todos/8", "/todos/9":
			if method != "GET" && method != "PUT" && method != "DELETE" {
				c.Header("Allow", allowedMethods)
				c.AbortWithStatus(http.StatusMethodNotAllowed)
				return
			}
		default:
			if strings.HasPrefix(path, "/todos/") {
				if method != "GET" && method != "PUT" && method != "DELETE" {
					c.Header("Allow", allowedMethods)
					c.AbortWithStatus(http.StatusMethodNotAllowed)
					return
				}
			}
		}

		c.Next()
	}
}
