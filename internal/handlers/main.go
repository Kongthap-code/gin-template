package handlers

import (
	"go.mongodb.org/mongo-driver/mongo"
)

type Handler struct {
	Client *mongo.Database
}

func New(db *mongo.Database) Handler {
	return Handler{Client: db}
}
