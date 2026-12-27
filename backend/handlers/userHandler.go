
package handlers

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"backend/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	UserCollection *mongo.Collection
}

func (h *UserHandler) LoginHandler(c *gin.Context) {
	var request models.LoginRequest

	
	if err := c.ShouldBindJSON(&request); err != nil {
		log.Println("JSON binding error:", err)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid email or password format",
		})
		return
	}

	
	ctx, cancel := context.WithTimeout(
		c.Request.Context(),
		10*time.Second,
	)
	defer cancel()

	
	var user models.RegisterRequest

	err := h.UserCollection.FindOne(
		ctx,
		bson.M{"email": request.Email},
	).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Println("User not found:", request.Email)

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid email or password",
			})
			return
		}
		log.Println("Logged-in user ID:", user.ID.Hex())
		log.Println("MongoDB lookup error:", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}

	

	
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(request.Password),
	)

	if err != nil {
		

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid email or password",
		})
		return
	}

	

	
	secretKey := os.Getenv("JWT_SECRET")

	if secretKey == "" {
		

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Server configuration error",
		})
		return
	}

	
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": user.ID.Hex(),
			"exp": time.Now().Add(24 * time.Hour).Unix(),
		},
	)

	tokenString, err := token.SignedString([]byte(secretKey))

	if err != nil {
		

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate token",
		})
		return
	}

	
	c.SetSameSite(http.SameSiteLaxMode)

	c.SetCookie("access_token", tokenString, 24*60*60, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message":"Login successful",
	})
}
