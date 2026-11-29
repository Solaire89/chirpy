package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Solaire89/chirpy/internal/auth"
	"github.com/Solaire89/chirpy/internal/database"
	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

func (a *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type userParams struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	param := userParams{}
	if err := decoder.Decode(&param); err != nil {
		respondWithError(w, http.StatusBadRequest, "bad request")
		return
	}
	hashPassword, err := auth.HashPassword(param.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error hashing password")
		return
	}
	user, err := a.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          param.Email,
		HashedPassword: hashPassword,
	})
	if err != nil {
		log.Printf("error creating user: %s", err)
		respondWithError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	token, err := auth.MakeJWT(user.ID, a.Secret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating token")
		return
	}

	baseTime := time.Now()
	sixtyDays := time.Hour * 24 * 60
	futureTime := baseTime.Add(sixtyDays)

	refreshTokenParams := database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: futureTime,
	}

	refreshToken, err := a.db.CreateRefreshToken(r.Context(), refreshTokenParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating refresh token")
		return
	}

	userParam := User{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        token,
		RefreshToken: refreshToken.Token,
		IsChirpyRed:  user.IsChirpyRed,
	}

	respondWithJSON(w, http.StatusCreated, userParam)
}

func (a *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type loginParams struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	loginParam := loginParams{}
	if err := decoder.Decode(&loginParam); err != nil {
		respondWithError(w, http.StatusBadRequest, "bad request")
		return
	}
	user, err := a.db.LoginEmail(r.Context(), loginParam.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error getting user")
		return
	}
	authPassword, err := auth.CheckPasswordHash(loginParam.Password, user.HashedPassword)
	if err != nil || authPassword == false {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	token, err := auth.MakeJWT(user.ID, a.Secret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating token")
		return
	}

	baseTime := time.Now()
	sixtyDays := time.Hour * 24 * 60
	futureTime := baseTime.Add(sixtyDays)

	refreshTokenParams := database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: futureTime,
	}

	refreshToken, err := a.db.CreateRefreshToken(r.Context(), refreshTokenParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating refresh token")
		return
	}

	loginUser := User{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        token,
		RefreshToken: refreshToken.Token,
		IsChirpyRed:  user.IsChirpyRed,
	}

	respondWithJSON(w, http.StatusOK, loginUser)
}

func (a *apiConfig) handlerUpdateEmailPassword(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	userID, err := auth.ValidateJWT(token, a.Secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	type loginParams struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	loginParam := loginParams{}
	if err := decoder.Decode(&loginParam); err != nil {
		respondWithError(w, http.StatusBadRequest, "bad request")
		return
	}

	hashPassword, err := auth.HashPassword(loginParam.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error hashing password")
		return
	}
	user, err := a.db.ChangeEmailAndPassword(r.Context(), database.ChangeEmailAndPasswordParams{
		Email:          loginParam.Email,
		HashedPassword: hashPassword,
		ID:             userID,
	})
	if err != nil {
		log.Printf("error updating user: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	updatedUser := User{
		ID:          user.ID,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	respondWithJSON(w, http.StatusOK, updatedUser)
}

func (a *apiConfig) handlerUpgradeUserToRed(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		}
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	if err := decoder.Decode(&params); err != nil {
		respondWithError(w, http.StatusBadRequest, "Bad request")
		return
	}

	apikey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find API key")
		return
	}

	if apikey != a.PolkaKey {
		respondWithError(w, http.StatusUnauthorized, "Api key is invalid")
		return
	}

	if params.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	_, err = a.db.UpgradeUserChirpyRed(r.Context(), params.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "User not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
