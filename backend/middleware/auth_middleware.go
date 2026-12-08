
package middleware

import (
    "net/http"
    "os"
    

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "go.mongodb.org/mongo-driver/v2/bson"
)

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {

        tokenString, err := c.Cookie("access_token")

        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error" : "Please login first",
            })
            c.Abort()
            return
        }

        

        // 3. Get JWT secret
        secretKey := os.Getenv("JWT_SECRET")

        if secretKey == "" {
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": "Server configuration error",
            })
            c.Abort()
            return
        }

        // 4. Parse and verify token
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {

            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, jwt.ErrSignatureInvalid
            }

            return []byte(secretKey), nil
        })

        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid or expired token",
            })
            c.Abort()
            return
        }

        // 5. Extract user ID from JWT claims
        claims, ok := token.Claims.(jwt.MapClaims)

        if !ok {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid token claims",
            })
            c.Abort()
            return
        }

        userIDString, ok := claims["sub"].(string)

        if !ok {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "User ID missing from token",
            })
            c.Abort()
            return
        }

        // 6. Convert string ID into MongoDB ObjectID
        userID, err := bson.ObjectIDFromHex(userIDString)

        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid user ID",
            })
            c.Abort()
            return
        }

        // 7. Store user ID in Gin context
        c.Set("userID", userID)

        c.Next()
    }
}
