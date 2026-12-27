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
	ID bson.ObjectID `bson:"_id" json:"id"`
	Text string `bson:"text" json:"text"`
	VoteCount int `bson:"vote_count" json:"vote_count"`
}


type CastVoteRequest struct {
    OptionIDs []string `json:"option_ids" binding:"required,min=1"`
}
