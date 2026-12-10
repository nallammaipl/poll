package main

import (
	"backend/handlers"
	"backend/middleware"
	"context"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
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
		AllowCredentials: true,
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
	pollsCollection := database.Collection("polls")

	

	registerHandler := &handlers.RegisterHandler{
    UserCollection: usersCollection,
}
	loginHandler := &handlers.UserHandler{
		UserCollection : usersCollection,
	}

	pollHandler := &handlers.CreatePoll {
		PollCollection : pollsCollection,
	}

	myPollsHandler := handlers.PollCollection{
    PollCollection: pollsCollection,
}
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message" : "Gin and MongoDB are connected",
		})
	})


	router.POST("/login", loginHandler.LoginHandler)

	router.POST("/register", registerHandler.RegisterUser)
	router.POST("/api/create",middleware.AuthMiddleware(),pollHandler.NewPoll)
	router.GET("/api/view",middleware.AuthMiddleware(),myPollsHandler.GetMyPolls)
	router.PUT("/api/update/:id", middleware.AuthMiddleware(), myPollsHandler.UpdatePoll)
	router.DELETE("/api/delete/:id", middleware.AuthMiddleware(),myPollsHandler.DeletePoll)
	router.POST("/logout", handlers.Logout)
	router.Run(":8000")
}