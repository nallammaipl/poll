package main

import (
	"backend/handlers"
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
)

func main(){
	router := gin.Default();
	
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
		},
		AllowMethods: []string{
			"GET", "POST", "PUT", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Authorization",
		},
	}))

	client, err := handlers.ConnectDB()
	if err != nil {
		log.Fatal("MongoDB connection failed: ", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := client.Disconnect(ctx); err != nil {
			log.Println("MongoDB diconnect err:", err)
		}
	}()

	database := client.Database("poll-test-app")
	usersCollection := database.Collection("users")
	_ = usersCollection
	

	registerHandler := &handlers.RegisterHandler{
    UserCollection: usersCollection,
}
	loginHandler := &handlers.UserHandler{
		UserCollection : usersCollection,
	}
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message" : "Gin and MongoDB are connected",
		})
	})


	router.POST("/login", loginHandler.LoginHandler)

	router.POST("/register", registerHandler.RegisterUser)
	router.Run(":8000")
}