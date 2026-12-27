package handlers

import (
	"backend/models"
	"context"
	
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PollCollection struct {
	PollCollection *mongo.Collection
}
func (h *PollCollection) GetMyPolls (c *gin.Context) {
	
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error":"Unauthorized"})
			return
		}
		filter := bson.M{"creator_id": userID}
		findOpts := options.Find().SetSort(bson.D{{Key:"created_at", Value:-1}})

		cursor, err := h.PollCollection.Find(c.Request.Context(), filter, findOpts)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error":"Failed to fetch polls"})
			return
		}
		defer cursor.Close(c.Request.Context())

		polls := make([]models.Poll, 0)
		if err := cursor.All(c.Request.Context(), &polls); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error":"Failed to decode polls"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"count": len(polls),
			"polls":polls,
		})
	}

func (h *PollCollection) UpdatePoll (c *gin.Context){
	pollID := c.Param("id")

	objectID, err := bson.ObjectIDFromHex(pollID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error" : "Invalid poll ID",
		})
		return
	}
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error" : "Please login first",
		})
		return
	}
	var request models.CreatePollRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error" : "Invalid poll data",
		})
		return
	}
	updatedOptions := make([]bson.M, 0)

	for _, option := range request.Options {
		updatedOptions = append(updatedOptions, bson.M{"text":option, "vote_count":0,})
	}

	filter := bson.M {
		"_id" : objectID,
		"creator_id": userID,
	}

	update := bson.M {
		"$set": bson.M {
			"question" : request.Question,
			"options" : updatedOptions,
			"allow_multiple" : request.AllowMultiple,
			"expire_at" : request.ExpiresAt,

		},
	}
	result, err := h.PollCollection.UpdateOne(c.Request.Context(), filter, update)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error" : "Failed to update poll",
		})
		return
	}
	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error" : "Poll not found or you are not the owner",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message" : "Poll updated successfully",
	})
}

func (h *PollCollection) DeletePoll (c *gin.Context) {
		pollID := c.Param("id")
		objectID, err := bson.ObjectIDFromHex(pollID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error" : "Invalid poll ID",
			})
			return
		}
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error" : "Please login first",
			})
			return
		}
		

		
		filter := bson.M{
			"_id" : objectID,
			"creator_id" : userID,
		}
		
		result, err := h.PollCollection.DeleteOne(c.Request.Context(), filter)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error" : "Failed to delete poll",
			})
			return
		}
		if result.DeletedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H {
				"error" : "Poll not found or you are not the owner",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message" : "Poll deleted successfully",
		})
}
func (h *PollCollection) GetSharedPoll (c *gin.Context) {
	pollID := c.Param("id")
	objID, err := bson.ObjectIDFromHex(pollID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H {
			"error" : "Invalid poll ID",
		})
		return
	}
	
	
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second,)
	defer cancel()
	var share models.Poll 
	err = h.PollCollection.FindOne(ctx, bson.M{"_id" : objID},).Decode(&share)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{
				"error" :"Poll not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error" : "Failed to retrive poll",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H {
		"id" : share.ID.Hex(),
		"question" : share.Question,
		"options" : share.Options,
		"allow_multiple" : share.AllowMultiple,
		"created_at" : share.CreateAt,
		"expires_at" : share.ExpiresAt,

	})

}
func Logout(c *gin.Context) {
    c.SetCookie(
        "access_token",
        "",
        -1,
        "/",
        "",
        false,
        true,
    )

    c.JSON(http.StatusOK, gin.H{
        "message": "Logged out successfully",
    })
}
 