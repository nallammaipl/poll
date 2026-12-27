package main

import (
	"backend/handlers"
	"backend/middleware"
	"context"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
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
	voteCollection := database.Collection("votes")
	
	
	_, err = voteCollection.Indexes().CreateOne(
		context.Background(), mongo.IndexModel{
			Keys: bson.D{
				{Key: "poll_id", Value: 1},
				{Key: "user_id", Value: 1,},
			},
			Options: options.Index().SetUnique(true),
		},
	)
	if err != nil {
		log.Fatal("Failed to create vote index:", err)
	}
	
	log.Println("Vote collection index created successfully")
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
	voteHandler := handlers.VoteHandler{
    PollCollection: pollsCollection,
    VoteCollection: voteCollection,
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
	router.GET("/api/share/:id", myPollsHandler.GetSharedPoll)
	router.POST("/api/vote/:pollId", middleware.AuthMiddleware(), voteHandler.CastVote)
	router.POST("/logout", handlers.Logout)
	router.Run(":8000")
}