package main

import (
"log"

"github.com/gin-gonic/gin"
"github.com/joho/godotenv"
"github.com/kongthap-code/gin-template/internal/handlers"
"go.mongodb.org/mongo-driver/mongo"
"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
  r := gin.Default()
  err := godotenv.Load(".env")

  db, err := mongo.Connect(nil, options.Client().ApplyURI("mongodb://localhost:27017/"))
  	if err != nil {
  		log.Fatal(err)
  	}

  h := handlers.New(db.Database("gin-template"))

  v1 := r.Group("/v1")
  v1.POST("/login", h.Login)
  v1.POST("/register", h.Register)

  r.Run()
}
