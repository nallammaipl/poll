package models
import (
	"time"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Option struct {
	ID bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Text string `bson:"text" json:"text"`
	VoteCount int `bson:"vote_count" json:"vote_count"`
}

type Poll struct {
	ID bson.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatorID bson.ObjectID `bson:"creator_id" json:"creator_id"`
	Question string `bson:"question" json:"question"`
	AllowMultiple bool `bson:"allow_multiple" json:"allow_multiple"`
	Options []Option `bson:"options" json:"options"`
	ExpiresAt *time.Time `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
	CreateAt time.Time `bson:"created_at" json:"created_at"`

}