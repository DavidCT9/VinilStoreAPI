package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	initDefaultAlbums()
	initDefaultUsers()

	router := gin.Default()

	router.POST("/register", Register)
	router.GET("/login", Login)
	router.GET("/logout", Logout)

	router.GET("/albums", GetAlbums)
	router.GET("/albums/:id", GetAlbumById)
	router.POST("/createAlbum", CreateAlbum)

	router.GET("/status", GetStatus)

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
