package models

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Goal struct {
    ID                 primitive.ObjectID `bson:"_id,omitempty"`
    UserID             string             `bson:"userId"`
    GoalName           string             `bson:"goalName"`
    CurrentAmount      float64            `bson:"currentAmount"`
    GoalAmount         float64            `bson:"goalAmount"`
    Status             string             `bson:"status"`
    SelectedCategories []string           `bson:"selectedCategories"`
    CreatedAt          time.Time          `bson:"createdAt"`
    UpdatedAt          time.Time          `bson:"updatedAt"`
}

func (g *Goal) Save() (primitive.ObjectID, error) {
    if client == nil {
        return primitive.NilObjectID, mongo.ErrClientDisconnected
    }
    collection := client.Database("spendzen").Collection("goals")
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    now := time.Now().UTC()
    g.CreatedAt = now
    g.UpdatedAt = now

    result, err := collection.InsertOne(ctx, g)
    if err != nil {
        return primitive.NilObjectID, err
    }

    oid, ok := result.InsertedID.(primitive.ObjectID)
    if !ok {
        return primitive.NilObjectID, mongo.ErrNilDocument
    }

    return oid, nil
}

func HasGoals(userId string) (bool, error) {
    if client == nil {
        return false, mongo.ErrClientDisconnected
    }
    collection := client.Database("spendzen").Collection("goals")
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    count, err := collection.CountDocuments(ctx, bson.M{"userId": userId})
    if err != nil {
        return false, err
    }
    return count > 0, nil
}
