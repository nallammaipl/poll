
package handlers

import (
	"backend/models"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type VoteHandler struct {
	PollCollection *mongo.Collection
	VoteCollection *mongo.Collection
}

func (h *VoteHandler) CastVote(c *gin.Context) {

	
	pollID, err := bson.ObjectIDFromHex(c.Param("pollId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid poll ID",
		})
		return
	}

	
	userValue, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Please login first",
		})
		return
	}

	userID, ok := userValue.(bson.ObjectID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	
	var request models.CastVoteRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Please select at least one option",
		})
		return
	}

	
	optionIDs := make([]bson.ObjectID, 0, len(request.OptionIDs))
	seen := make(map[bson.ObjectID]bool)

	for _, id := range request.OptionIDs {
		optionID, err := bson.ObjectIDFromHex(id)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid option ID",
			})
			return
		}

		if seen[optionID] {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Duplicate options are not allowed",
			})
			return
		}

		seen[optionID] = true
		optionIDs = append(optionIDs, optionID)
	}

	
	var poll models.CreatePoll

	err = h.PollCollection.FindOne(
		c.Request.Context(),
		bson.M{"_id": pollID},
	).Decode(&poll)

	if errors.Is(err, mongo.ErrNoDocuments) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Poll not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to retrieve poll",
		})
		return
	}

	
	if poll.ExpiresAt != nil && time.Now().After(*poll.ExpiresAt) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "This poll has expired",
		})
		return
	}

	
	if !poll.AllowMultiple && len(optionIDs) != 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "This poll allows only one option",
		})
		return
	}

	
	validOptions := make(map[bson.ObjectID]bool)

	for _, option := range poll.Options {
		validOptions[option.ID] = true
	}

	for _, optionID := range optionIDs {
		if !validOptions[optionID] {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "One or more selected options are invalid",
			})
			return
		}
	}

	
	client := h.PollCollection.Database().Client()

	session, err := client.StartSession()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to start voting session",
		})
		return
	}
	defer session.EndSession(c.Request.Context())

	vote := models.Vote{
    ID:        bson.NewObjectID(),
    PollID:    pollID,
    VoterID:   userID,
    OptionIDs: optionIDs,
    CreatedAt: time.Now(),
}

	_, err = session.WithTransaction(
		c.Request.Context(),
		func(ctx context.Context) (interface{}, error) {

			
			for _, optionID := range optionIDs {
				_, err := h.PollCollection.UpdateOne(
					ctx,
					bson.M{
						"_id":        pollID,
						"options._id": optionID,
					},
					bson.M{
						"$inc": bson.M{
							"options.$.vote_count": 1,
						},
					},
				)

				if err != nil {
					return nil, err
				}
			}

			
			_, err := h.VoteCollection.InsertOne(ctx, vote)
			if err != nil {
				return nil, err
			}

			return nil, nil
		},
	)

	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "You have already voted in this poll",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to submit vote",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Vote submitted successfully",
	})
}
