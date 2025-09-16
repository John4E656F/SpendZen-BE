package main

import (
	"log"
	"net/http"
	"os"
	"spendzen/handlers"
	"spendzen/models"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var db = make(map[string]string)

func setupRouter() *gin.Engine {
    r := gin.Default()

    // Ping test
    r.GET("/ping", func(c *gin.Context) {
        c.String(http.StatusOK, "pong")
    })

    // User save endpoint
    r.POST("/user/save", handlers.SaveUserHandler)
    r.GET("/user", handlers.GetAllUsersHandler)
    r.GET("/user/status", handlers.CheckUserStatusHandler)

    r.POST("/goal/save", handlers.SaveGoalHandler)

    // Get user value from local map (example)
    r.GET("/user/:name", func(c *gin.Context) {
        user := c.Params.ByName("name")
        value, ok := db[user]
        if ok {
            c.JSON(http.StatusOK, gin.H{"user": user, "value": value})
        } else {
            c.JSON(http.StatusOK, gin.H{"user": user, "status": "no value"})
        }
    })

    // Authorized group with BasicAuth middleware
    authorized := r.Group("/", gin.BasicAuth(gin.Accounts{
        "foo":  "bar", 
        "manu": "123", 
    }))

    authorized.POST("admin", func(c *gin.Context) {
        user := c.MustGet(gin.AuthUserKey).(string)

        var json struct {
            Value string `json:"value" binding:"required"`
        }

        if c.Bind(&json) == nil {
            db[user] = json.Value
            c.JSON(http.StatusOK, gin.H{"status": "ok"})
        }
    })

    return r
}

func main() {
    // Load .env variables
    if err := godotenv.Load(); err != nil {
        log.Println("Warning: No .env file found, reading config from environment variables")
    }

    // Get MongoDB URI from env variable
    uri := os.Getenv("MONGODB_URI")
    if uri == "" {
        log.Fatal("MONGODB_URI environment variable is required")
    }

    // Initialize MongoDB connection once
    models.InitMongoDB(uri)

    r := setupRouter()
    r.Run(":8080")
}
