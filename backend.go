package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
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
	tokens = make(map[string]string)
	mutex  = &sync.Mutex{}
	users  = make(map[string]string)
)

func generateUniqueToken() string {
	for {
		b := make([]byte, 10)
		for i := range b {
			b[i] = chars[rand.Intn(len(chars))]
		}
		t := string(b)
		mutex.Lock()
		_, exists := tokens[t]
		mutex.Unlock()
		if !exists {
			return t
		}
	}
}

func getTokenAndUser(context *gin.Context) (username string, token string, err error) {
	header := context.GetHeader("Authorization")
	if header == "" {
		return "", "", fmt.Errorf("no token provided, include 'Authorization: Bearer <token>'")
	}

	const prefix = "Bearer "

	if len(header) <= len(prefix) || header[:len(prefix)] != prefix {
		return "", "", fmt.Errorf("invalid Authorization header format, expected 'Bearer <token>'")
	}

	token = header[len(prefix):]

	mutex.Lock()
	defer mutex.Unlock()
	username, exists := tokens[token]
	if !exists {
		return "", "", fmt.Errorf("Token invalid or expired, please login again")
	}

	return username, token, nil
}

func Register(context *gin.Context) {
	var request struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(400, gin.H{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
		return
	}

	mutex.Lock()
	defer mutex.Unlock()

	if _, exists := users[request.Username]; exists {
		context.JSON(400, gin.H{
			"message": fmt.Sprintf("User '%s' already exists", request.Username),
		})
		return
	}

	users[request.Username] = request.Password

	context.JSON(200, gin.H{
		"message": "User registered successfully",
	})
}

func Login(context *gin.Context) {
	username, password, ok := context.Request.BasicAuth()

	if !ok {
		context.JSON(400, gin.H{
			"message": "please provide username and password in Basic Auth format",
		})
		return
	}

	mutex.Lock()
	expectedPassword, userExists := users[username]
	mutex.Unlock()

	if !userExists || expectedPassword != password {
		context.JSON(401, gin.H{
			"message": "invalid username or password",
		})
		return
	}

	token := generateUniqueToken()
	mutex.Lock()
	tokens[token] = username
	mutex.Unlock()

	context.JSON(200, gin.H{
		"message": fmt.Sprintf("Hi %s! Welcome to the Vinyl Store API. (Save your token)", username),
		"token":   token,
	})
}

func Logout(context *gin.Context) {
	username, token, err := getTokenAndUser(context)

	if err != nil {
		context.JSON(400, gin.H{
			"message": err.Error(),
		})

		return
	}

	mutex.Lock()
	delete(tokens, token)
	mutex.Unlock()

	context.JSON(200, gin.H{
		"message": fmt.Sprintf("Bye %s, you have been logged out. Your token has been removed.", username),
	})
}

func GetAlbums(context *gin.Context) {
	_, _, err := getTokenAndUser(context)
	if err != nil {
		context.JSON(400, gin.H{
			"message": err.Error(),
		})

		return
	}

	albums := getAllVinyls()

	context.JSON(200, albums)
}

func GetAlbumById(context *gin.Context) {
	_, _, err := getTokenAndUser(context)
	if err != nil {
		context.JSON(400, gin.H{
			"message": err.Error(),
		})

		return
	}

	id, err := strconv.Atoi(context.Param("id"))
	if err != nil || id < 0 {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid album id"})
		return
	}

	vinyl, success := getVinyl(id)

	if success {
		context.JSON(200, []Vinyl{vinyl})
	} else {
		context.JSON(404, gin.H{
			"message": "Album not found",
		})
	}
}

func CreateAlbum(context *gin.Context) {
	_, _, err := getTokenAndUser(context)
	if err != nil {
		context.JSON(400, gin.H{
			"message": err.Error(),
		})

		return
	}

	var request CreateVinylRequest

	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(400, gin.H{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
		return
	}

	created, err := createVinyl(request.Id, request.Title, request.Artist, request.Price)

	if err != nil {
		context.JSON(400, gin.H{
			"message": err.Error(),
		})
		return
	}

	context.JSON(200, created)
}

func GetStatus(c *gin.Context) {
	username, _, err := getTokenAndUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Hi %s, the DPIP System is Up and Running", username),
		"time":    time.Now().Format("2006-01-02 15:04:05"),
	})
}

func initDefaultUsers() {
	users["admin"] = "admin123"
	users["user"] = "user123"
	users["guest"] = "guest123"
}
