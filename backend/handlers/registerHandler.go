
package handlers

import (
	"backend/models"
	"context"
	"net/http"
	"time"
	

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

type RegisterHandler struct {
	UserCollection *mongo.Collection
}

func (h *RegisterHandler) RegisterUser(c *gin.Context) {

	
	var newUser models.RegisterRequest

	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Please provide a valid username, email and password. Password must contain at least 6 characters.",
		})
		return
	}

	
	ctx, cancel := context.WithTimeout(
		c.Request.Context(),
		10*time.Second,
	)
	defer cancel()

	
	count, err := h.UserCollection.CountDocuments(
		ctx,
		bson.M{"email": newUser.Email},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}

	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Email already registered",
		})
		return
	}

	
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(newUser.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to hash password",
		})
		return
	}

	newUser.Password = string(hashedPassword)

	
	result, err := h.UserCollection.InsertOne(ctx, newUser)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create user",
		})
		return
	}
	insertedID, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
    c.JSON(http.StatusInternalServerError, gin.H{
        "error": "Failed to retrieve user ID",
    })
    return
}
	
	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"userId":  insertedID.Hex(),
	})
	_ = result
}
