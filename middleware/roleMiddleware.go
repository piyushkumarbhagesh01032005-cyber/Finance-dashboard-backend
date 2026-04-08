package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthorizeRole(roles ...string) gin.HandlerFunc {

	return func(c *gin.Context) {

		userRole, exists := c.Get("role")

		if !exists {

			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "Role not found",
			})

			c.Abort()
			return
		}

		role := userRole.(string)

		for _, allowedRole := range roles {

			if role == allowedRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "Access denied",
		})

		c.Abort()
	}
}
