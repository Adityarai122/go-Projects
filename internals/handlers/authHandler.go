package handlers

import (
	"encoding/json"
	"net/http"
	"pratice/internals/models"
	"pratice/internals/repositories"
	"pratice/internals/response"
	"pratice/internals/utils"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var userRepo = repositories.NewMongoUserRepo()


func RegisterUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "Invalid payload", err)
		return
	}

	// Password hashing
	hash, _ := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	user.Password = string(hash)

	createdUser, err := userRepo.Create(&user)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "Failed to create user", err)
		return
	}

	response.SendResponse(w, http.StatusCreated, createdUser, "User registered successfully")
}




func LoginUser(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    var input struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        response.ErrorResponse(w, http.StatusBadRequest, "Invalid payload", err)
        return
    }

    input.Password = strings.TrimSpace(input.Password)

    user, err := userRepo.Authenticate(input.Email, input.Password)
    if err != nil {
        response.ErrorResponse(w, http.StatusUnauthorized, "Invalid email or password", err)
        return
    }

    token, err := utils.GenerateJWT(user.ID.Hex())
    if err != nil {
        response.ErrorResponse(w, http.StatusInternalServerError, "Failed to generate token", err)
        return
    }

    response.SendResponse(w, http.StatusOK, map[string]string{"token": token}, "Login successful")
}


