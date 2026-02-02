package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kongthap-code/gin-template/internal/models"
	"github.com/kongthap-code/gin-template/internal/utils"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

func (h *Handler) Login(r *gin.Context) {

	var input struct {
		Username string `json:"username" bson:"username" binding:"required"`
		Password string `json:"password" bson:"password" binding:"required"`
	}

	coll := h.Client.Collection("users")

	if err := r.BindJSON(&input); err != nil {
		r.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var result models.User
	err := coll.FindOne(nil, bson.D{{Key: "username", Value: input.Username}}).Decode(&result)
	err = bcrypt.CompareHashAndPassword([]byte(result.Password), []byte(input.Password))

	if err != nil {
		r.JSON(http.StatusBadRequest, gin.H{"error": "Please provide a valid email address and password."})
		return
	}

	refresh_token, _ := utils.JwtRefresh(result.ID)
	r.SetCookie("refresh", refresh_token, 3600, "/", "localhost", false, true)

	access_token, _ := utils.JwtSign(result.ID)

	r.JSON(http.StatusOK, gin.H{
		"access_token":  access_token,
		"refresh_token": refresh_token,
	})
}

func (h *Handler) Register(r *gin.Context) {
	var input models.User
	coll := h.Client.Collection("users")

	if err := r.BindJSON(&input); err != nil {
		r.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	count, err := coll.CountDocuments(nil, bson.D{{Key: "username", Value: input.Username}})
	if err != nil {
		panic(err)
	}
	if count == 1 {
		r.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Username already exists"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	users, err := coll.InsertOne(nil, models.NewUser(input.Username, string(hashedPassword), input.Name))
	if err != nil {
		panic(err)
	}

	access_token, _ := utils.JwtSign(users.InsertedID)
	refresh_token, _ := utils.JwtRefresh(users.InsertedID)

	r.JSON(http.StatusOK, gin.H{
		"access_token":  access_token,
		"refresh_token": refresh_token,
	})
}