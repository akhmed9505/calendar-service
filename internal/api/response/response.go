// Package response provides standardized helpers for sending HTTP responses.
package response

import "github.com/gin-gonic/gin"

// OK sends a 200 OK response with the provided data in a standardized success format.
func OK(c *gin.Context, data interface{}) {
	c.JSON(200, gin.H{"result": data})
}

// Created sends a 201 Created response for successfully created resources.
func Created(c *gin.Context, data interface{}) {
	c.JSON(201, gin.H{"result": data})
}

// BadRequest sends a 400 Bad Request response with a descriptive error message.
func BadRequest(c *gin.Context, message interface{}) {
	c.AbortWithStatusJSON(400, gin.H{"error": message})
}

// ServiceUnavailable sends a 503 Service Unavailable response when the request cannot be processed.
func ServiceUnavailable(c *gin.Context, message interface{}) {
	c.AbortWithStatusJSON(503, gin.H{"error": message})
}

// InternalError sends a 500 Internal Server Error response for unexpected server-side failures.
func InternalError(c *gin.Context, message interface{}) {
	c.AbortWithStatusJSON(500, gin.H{"error": message})
}
