package handlers

import (
	
	"backend/models"
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type CreatePoll struct {
	PollCollection *mongo.Collection
}

func (h *CreatePoll) NewPoll(c *gin.Context)  {
	var newPoll models.CreatePollRequest

	if err := c.ShouldBindJSON(&newPoll); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid poll data",
		})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second,)
	defer cancel()
	count, err := h.PollCollection.CountDocuments(ctx, bson.M{"question": newPoll.Question},)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error" : "Database error",
		})
		return
	}
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"error":"Question already exist",
		})
		return
	}

	newPoll.Question = strings.TrimSpace(newPoll.Question)

	if newPoll.Question == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":"Poll question is required",
		})
		return
	}

	if len(newPoll.Options) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":"A poll must have atleast two options",
		})
		return
	}

	userValue, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":"User not authenticated",
		})
		return
	}
	creatorID, ok := userValue.(bson.ObjectID)

	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":"Invalid user ID",
		})
		return
	}

	pollOptions := make([]models.Options, 0, len(newPoll.Options))
	seen := make(map[string]bool)
	for _, option := range newPoll.Options {
		option := strings.TrimSpace(option)

		if option == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":"Options cannot be empty",
			})
			return
		}
		key := strings.ToLower(option)
		if seen[key] {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Duplicate options are not allowed",
			})
			return
		}
		seen[key] = true

		pollOptions = append(pollOptions, models.Options{
			ID: bson.NewObjectID(),
			Text: option,
			VoteCount: 0,
		})

	}
	if newPoll.ExpiresAt != nil && !newPoll.ExpiresAt.After(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":"Expiration date must be in future",
		})
		return
	}
	poll := models.CreatePoll{
		ID: bson.NewObjectID(),
		Question: newPoll.Question,
		CreatorID: creatorID,
		AllowMultiple: newPoll.AllowMultiple,
		Options: pollOptions,
		ExpiresAt: newPoll.ExpiresAt,
		CreatedAt: time.Now(),
	}

	_, err = h.PollCollection.InsertOne(c.Request.Context(), poll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":"Failed to create poll",
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message":"Poll created successfully",
		"poll":poll,
	})
	}


