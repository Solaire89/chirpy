package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Solaire89/chirpy/internal/auth"
	"github.com/Solaire89/chirpy/internal/database"
	"github.com/google/uuid"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    uuid.UUID `json:"user_id"`
	Body      string    `json:"body"`
}

func (a *apiConfig) handlerPostChirp(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
		Token  string    `json:"token"`
	}

	decoder := json.NewDecoder(r.Body)
	param := params{}
	err := decoder.Decode(&param)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error decoding request")
		return
	}

	authToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error obtaining token")
		return
	}

	userID, err := auth.ValidateJWT(authToken, a.Secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if len(param.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}
	param.Body = censorBadWord(param.Body)
	chirp := database.CreateChirpParams{
		Body:   param.Body,
		UserID: userID,
	}

	c, err := a.db.CreateChirp(r.Context(), chirp)
	if err != nil {
		log.Printf("Error: %s", err)
		respondWithError(w, http.StatusBadRequest, "Couldn't create chirp")
		return
	}

	respondWithJSON(w, 201, Chirp{
		ID:        c.ID,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		UserID:    c.UserID,
		Body:      c.Body,
	})
}

func (a *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirpIDString := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(chirpIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp ID")
		return
	}

	chirp, err := a.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Error getting chirp")
		return
	}
	foundChirp := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		UserID:    chirp.UserID,
		Body:      chirp.Body,
	}
	respondWithJSON(w, http.StatusOK, foundChirp)
}

func authorIDFromRequest(r *http.Request) (uuid.UUID, error) {
	authorIDString := r.URL.Query().Get("author_id")
	if authorIDString == "" {
		return uuid.Nil, nil
	}
	authorID, err := uuid.Parse(authorIDString)
	if err != nil {
		return uuid.Nil, err
	}
	return authorID, nil
}

func sortFromRequest(r *http.Request) string {
	sortStringRequest := r.URL.Query().Get("sort")
	if sortStringRequest == "" {
		return ""
	}
	return strings.ToLower(sortStringRequest)
}

func (a *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	authorID, err := authorIDFromRequest(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Bad request")
		return
	}

	var dbChirps []database.Chirp
	if authorID == uuid.Nil {
		dbChirps, err = a.db.GetChirps(r.Context())
	} else {
		dbChirps, err = a.db.GetChirpsFromID(r.Context(), authorID)
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	chirpResponse := make([]Chirp, len(dbChirps))
	for i, chirp := range dbChirps {
		chirpResponse[i] = Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			UserID:    chirp.UserID,
			Body:      chirp.Body,
		}
	}
	sortQuery := sortFromRequest(r)
	if sortQuery == "" {
		respondWithJSON(w, http.StatusOK, chirpResponse)
	} else if sortQuery == "asc" {
		sort.Slice(chirpResponse, func(i, j int) bool {
			return chirpResponse[i].CreatedAt.Before(chirpResponse[j].CreatedAt)
		})
		respondWithJSON(w, http.StatusOK, chirpResponse)
	} else if sortQuery == "desc" {
		sort.Slice(chirpResponse, func(i, j int) bool {
			return chirpResponse[i].CreatedAt.After(chirpResponse[j].CreatedAt)
		})
		respondWithJSON(w, http.StatusOK, chirpResponse)
	} else {
		respondWithError(w, http.StatusInternalServerError, "Error sorting the chirps")
	}
}

func (a *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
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

	chirpIDString := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(chirpIDString)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error parsing chirp ID")
		return
	}

	chirp, err := a.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't find chirp")
		return
	}

	if chirp.UserID != userID {
		respondWithError(w, http.StatusForbidden, "Forbidden")
	}

	d := database.DeleteChirpParams{ID: chirp.ID, UserID: userID}

	if err := a.db.DeleteChirp(r.Context(), d); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
