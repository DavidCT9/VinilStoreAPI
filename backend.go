package main

import (
	"math/rand"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type CreateVinylRequest struct {
	Id     int     `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

var (
	tokens = make(map[string]bool)
	mutex  = &sync.Mutex{}
)

func randomString() string {
	result := make([]byte, 10)

	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}

	mutex.Lock()
	defer mutex.Unlock()
	tokens[string(result)] = true

	return string(result)
}

func hasToken(context *gin.Context) bool {
	token := context.GetHeader("Authorization")
	if token == "" {
		context.JSON(400, gin.H{
			"message": "You dont have a token or your token is not valid anymore",
		})
		return false
	}
	// Ignoring bearer text
	token = token[7:]
	mutex.Lock()
	defer mutex.Unlock()
	if tokens[token] == true {
		return true
	}
	context.JSON(400, gin.H{
		"message": "You dont have a token or your token is not valid anymore",
	})
	return false
}

func Login(context *gin.Context) {
	token := randomString()
	context.JSON(200, gin.H{
		"message": "Hi username! Welcome to the Vinyl Store API. (Save your token)",
		"token":   token,
	})
	return
}

func Logout(context *gin.Context) {
	if hasToken(context) {
		context.JSON(200, gin.H{
			"message": "You have been logged out. Your token has been removed.",
		})
		tokenRemoval := context.GetHeader("Authorization")
		tokenRemoval = tokenRemoval[7:]
		mutex.Lock()
		defer mutex.Unlock()
		tokens[tokenRemoval] = false
	}
	return
}

func GetAlbums(context *gin.Context) {
	if hasToken(context) {
		albums := getAllVinyls()

		context.JSON(200, gin.H{
			"message": "Here are all the albums in the store",
			"albums":  albums,
		})
	}
	return
}

func GetAlbumById(context *gin.Context, id int) {
	if hasToken(context) {
		if id < 0 {
			context.JSON(400, gin.H{
				"message": "Invalid album id",
			})
			return
		}
		vinyl, success := getVinyl(id)
		if success {
			context.JSON(200, gin.H{
				"message": "Here is the album you requested",
				"album":   vinyl,
			})
		} else {
			context.JSON(404, gin.H{
				"message": "Album not found",
			})
		}

	}
	return
}

func CreateAlbum(context *gin.Context) {
	if hasToken(context) {

		var request CreateVinylRequest

		if err := context.ShouldBindJSON(&request); err != nil {
			context.JSON(400, gin.H{
				"message": "Invalid request body",
				"error":   err.Error(),
			})
			return
		}

		createVinyl(request.Id, request.Title, request.Artist, request.Price)

		context.JSON(200, gin.H{
			"message": "Album created",
			"albumId": request,
		})
	}
}

func GetStatus(context *gin.Context) {
	context.JSON(200, gin.H{
		"message": "The API is up and running",
		"time":    time.Now(),
	})
}
