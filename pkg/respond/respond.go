package respond

import "github.com/gin-gonic/gin"

func JSON(c *gin.Context, code int, data any) {
	c.JSON(code, gin.H{"data": data})
}

func Error(c *gin.Context, code int, msg string) {
	c.AbortWithStatusJSON(code, gin.H{"error": msg})
}
