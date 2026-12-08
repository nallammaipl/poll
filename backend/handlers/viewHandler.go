package handlers

import (
	"backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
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
