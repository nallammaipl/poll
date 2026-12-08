package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type CreatePollRequest struct {
	Question string `json:"question" binding:"required"`
	AllowMultiple bool `json:"allow_multiple"`
	Options []string `json:"options" binding:"required,min=2"`
	ExpiresAt *time.Time `json:"expires_at"`
}
type CreatePoll struct {
	ID bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Question string `bson:"question" json:"question"`
	CreatorID bson.ObjectID `bson:"creator_id" json:"creator_id"`
	AllowMultiple bool `bson:"allow_multiple" json:"allow_multiple"`
	Options []Options `bson:"options" json:"options"`
	ExpiresAt *time.Time `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

type Options struct {
	ID bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Text string `bson:"text" json:"text"`
	VoteCount int `bson:"vote_count" json:"vote_count"`
}
type Vote struct {
	ID bson.ObjectID `bson:"_id,omitempty" json:"id"`
	PollID  bson.ObjectID `bson:"poll_id" json:"poll_id"`
	OptionID  bson.ObjectID `bson:"option_id" json:"option_id"`
	UserID  bson.ObjectID `bson:"user_id" json:"user_id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}