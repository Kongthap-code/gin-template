package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type User struct {
	ID       primitive.ObjectID `bson:"_id"`
	Username string             `json:"username" bson:"username" binding:"required"`
	Password string             `json:"password" bson:"password" binding:"required"`
	Name     string             `json:"name" bson:"name" binding:"required"`
}

func NewUser(username string, password string, name string) *User {
	return &User{
		ID:       primitive.NewObjectID(),
		Username: username,
		Password: password,
		Name:     name,
	}
}
