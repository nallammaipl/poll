package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Vote struct {
	ID bson.ObjectID   `bson:"_id,omitempty" json:"id"` 
	PollID bson.ObjectID   `bson:"poll_id" json:"poll_id"`
	VoterID bson.ObjectID   `bson:"voter_id" json:"voter_id"`
	OptionIDs  []bson.ObjectID   `bson:"option_ids" json:"option_ids"`
	CreatedAt time.Time   `bson:"created_at" json:"created_at"` 
}