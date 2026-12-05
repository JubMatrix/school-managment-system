package utils

import "github.com/gin-gonic/gin"

// Success writes a standard JSON success response.
func Success(c *gin.Context, status int, data any, message string) {
	c.JSON(status, gin.H{
		"data":    data,
		"message": message,
	})
}

// Error writes a standard JSON error response.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"error": message,
	})
}
