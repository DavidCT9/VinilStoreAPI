package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func main() {
	// Create a Gin router with default middleware (logger and recovery)
	router := gin.Default()

	router.GET("/user/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.String(http.StatusOK, "Hello %s", name)
	})

	router.GET("/login", func(c *gin.Context) {
		Login(c)
	})

	router.GET("/logout", func(c *gin.Context) {
		Logout(c)
	})

	router.GET("/albums", func(c *gin.Context) {
		GetAlbums(c)
	})

	router.GET("/albums/:id", func(c *gin.Context) {
		id := c.Param("id")
		newId, err := strconv.Atoi(id)
		if err != nil {
			c.String(http.StatusBadRequest, "Invalid ID")
			return
		}
		GetAlbumById(c, newId)
	})

	router.POST("/createAlbum", func(c *gin.Context) {
		CreateAlbum(c)
	})

	router.GET("/status", func(c *gin.Context) {
		GetStatus(c)
	})

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	if err := router.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
