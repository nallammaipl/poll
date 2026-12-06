package models

import  "go.mongodb.org/mongo-driver/v2/bson"

type RegisterRequest struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Email    string        `bson:"email" json:"email" binding:"required,email"`
	Password string        `bson:"password" json:"password,omitempty" binding:"required,min=6"`
}
