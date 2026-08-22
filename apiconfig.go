package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/nctqt/chirpy/internal/auth"
	"github.com/nctqt/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	platform       string
	secret         string
	polkaKey       string
}

func (cfg *apiConfig) upgradeUserHandler(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		responseJson := returnError{Error: "Error reading key"}
		respondWithJSON(w, 401, responseJson)
		return
	}
	if apiKey != cfg.polkaKey {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(401)
		return
	}

	params := struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		}
	}{}

	err = json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		responseJson := returnError{Error: "Error decoding user params"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	if params.Event != "user.upgraded" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(204)
		return
	}

	_, err = cfg.db.UpgradeUser(r.Context(), params.Data.UserID)
	if err != nil {
		responseJson := returnError{Error: "Error upgrading user"}
		respondWithJSON(w, 404, responseJson)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(204)
}

func (cfg *apiConfig) deleteChirpByIdHandler(w http.ResponseWriter, r *http.Request) {
	headers := r.Header
	token, err := auth.GetBearerToken(headers)
	if err != nil {
		responseJson := returnError{Error: "Unauthorized"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	user, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		responseJson := returnError{Error: "Unauthorized"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	chirpID := r.PathValue("chirpID")
	uuid, err := uuid.Parse(chirpID)
	if err != nil {
		responseJson := returnError{Error: "Error parsing chirp uuid"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	chirp, err := cfg.db.GetChirpById(r.Context(), uuid)
	if err != nil {
		responseJson := returnError{Error: "Error retrieving chirp"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	if chirp.UserID != user {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(403)
		return
	}

	err = cfg.db.DeleteChirp(r.Context(), uuid)
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(500)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(204)
}

func (cfg *apiConfig) getChirpByIdHandler(w http.ResponseWriter, r *http.Request) {
	pathID := r.PathValue("chirpID")
	uuid, err := uuid.Parse(pathID)
	if err != nil {
		responseJson := returnError{Error: "Error parsing uuid"}
		respondWithJSON(w, 500, responseJson)
		return
	}
	chirp, err := cfg.db.GetChirpById(r.Context(), uuid)
	if err != nil {
		responseJson := returnError{Error: "Error retrieving chirp"}
		respondWithJSON(w, 404, responseJson)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	err = json.NewEncoder(w).Encode(chirp)
	if err != nil {
		responseJson := returnError{Error: "Error encoding chirps"}
		respondWithJSON(w, 500, responseJson)
		return
	}
}

func (cfg *apiConfig) getChirpsHandler(w http.ResponseWriter, r *http.Request) {
	sortOrder := r.URL.Query().Get("sort")
	authorId := r.URL.Query().Get("author_id")
	if authorId != "" {
		authUUID, err := uuid.Parse(authorId)
		if err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(500)
		}
		chirps, err := cfg.db.GetChirpsByUser(r.Context(), authUUID)
		if err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(500)
		}
		if sortOrder == "desc" {
			sort.Slice(chirps, func(i, j int) bool { return chirps[i].CreatedAt.After(chirps[j].CreatedAt) })
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		err = json.NewEncoder(w).Encode(chirps)
		if err != nil {
			responseJson := returnError{Error: "Error encoding chirps"}
			respondWithJSON(w, 500, responseJson)
			return
		}
		return
	}

	chirps, err := cfg.db.GetChirps(r.Context())
	if err != nil {
		responseJson := returnError{Error: "Error retrieving chirps"}
		respondWithJSON(w, 500, responseJson)
		return
	}
	if sortOrder == "desc" {
		sort.Slice(chirps, func(i, j int) bool { return chirps[i].CreatedAt.After(chirps[j].CreatedAt) })
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	err = json.NewEncoder(w).Encode(chirps)
	if err != nil {
		responseJson := returnError{Error: "Error encoding chirps"}
		respondWithJSON(w, 500, responseJson)
		return
	}
}

func (cfg *apiConfig) chirpsHandler(w http.ResponseWriter, r *http.Request) {
	headers := r.Header
	token, err := auth.GetBearerToken(headers)
	if err != nil {
		responseJson := returnError{Error: "Unauthorized"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	user, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		responseJson := returnError{Error: "Unauthorized"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := database.CreateChirpParams{}
	err = decoder.Decode(&params)
	if err != nil {
		responseJson := returnError{Error: "Error decoding chirp parameters"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	if len(params.Body) > 140 {
		responseJson := returnError{Error: "Chirp is too long"}
		respondWithJSON(w, 400, responseJson)
		return
	}

	cleaned := cleanText(params.Body)
	generatedChirp := database.CreateChirpParams{
		Body:   cleaned,
		UserID: user,
	}

	chirp, err := cfg.db.CreateChirp(r.Context(), generatedChirp)
	if err != nil {
		responseJson := returnError{Error: "Error creating chirp"}
		respondWithJSON(w, 500, responseJson)
		return
	}
	respondWithJSON(w, 201, chirp)
}

func (cfg *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {
	params := struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{}

	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		responseJson := returnError{Error: "Error decoding user params"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	userByEmail, err := cfg.db.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		responseJson := returnError{Error: "Incorrect email or password"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, userByEmail.HashedPassword)
	if err != nil {
		responseJson := returnError{Error: "Incorrect email or password"}
		respondWithJSON(w, 401, responseJson)
		return
	}
	if !match {
		responseJson := returnError{Error: "Incorrect email or password"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	expTime := time.Duration(3600) * time.Second
	signedToken, err := auth.MakeJWT(userByEmail.ID, cfg.secret, expTime)
	if err != nil {
		responseJson := returnError{Error: "Error creating token"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	refreshToken := auth.MakeRefreshToken()

	refreshParams := database.AddRefreshTokenParams{
		Token:     refreshToken,
		UserID:    userByEmail.ID,
		ExpiresAt: time.Now().AddDate(0, 0, 60),
		RevokedAt: sql.NullTime{},
	}

	_, err = cfg.db.AddRefreshToken(r.Context(), refreshParams)
	if err != nil {
		responseJson := returnError{Error: "Error adding token"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	responseStruct := struct {
		ID           uuid.UUID `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
		Email        string    `json:"email"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
		IsChirpyRed  bool      `json:"is_chirpy_red"`
	}{
		ID:           userByEmail.ID,
		CreatedAt:    userByEmail.CreatedAt,
		UpdatedAt:    userByEmail.UpdatedAt,
		Email:        userByEmail.Email,
		Token:        signedToken,
		RefreshToken: refreshToken,
		IsChirpyRed:  userByEmail.IsChirpyRed,
	}

	respondWithJSON(w, 200, responseStruct)
}

func (cfg *apiConfig) revokeHandler(w http.ResponseWriter, r *http.Request) {
	headers := r.Header
	rToken, err := auth.GetBearerToken(headers)
	if err != nil {
		responseJson := returnError{Error: "Unauthorized"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	err = cfg.db.Revoke(r.Context(), rToken)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(204)
	w.Write([]byte(""))
}

func (cfg *apiConfig) refreshHandler(w http.ResponseWriter, r *http.Request) {
	headers := r.Header
	rToken, err := auth.GetBearerToken(headers)
	if err != nil {
		responseJson := returnError{Error: "Unauthorized"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	refreshObj, err := cfg.db.LookupRefreshToken(r.Context(), rToken)
	if err != nil {
		responseJson := returnError{Error: "Error on lookup"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	expired := refreshObj.ExpiresAt.Before(time.Now())
	revoked := refreshObj.RevokedAt != sql.NullTime{}
	if expired || revoked {
		responseJson := returnError{Error: "Expired or revoked"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	expTime := time.Duration(3600) * time.Second
	token, err := auth.MakeJWT(refreshObj.UserID, cfg.secret, expTime)

	responseStruct := struct {
		Token string `json:"token"`
	}{
		Token: token,
	}
	respondWithJSON(w, 200, responseStruct)

}

func (cfg *apiConfig) putUserHandler(w http.ResponseWriter, r *http.Request) {
	headers := r.Header
	token, err := auth.GetBearerToken(headers)
	if err != nil {
		responseJson := returnError{Error: "Unauthorized"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	user, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		responseJson := returnError{Error: "Unauthorized"}
		respondWithJSON(w, 401, responseJson)
		return
	}

	params := struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{}

	err = json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		responseJson := returnError{Error: "Error decoding user params"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	hash, err := auth.HashPassword(params.Password)
	if err != nil {
		responseJson := returnError{Error: "Error hashing password"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	newUserInfo := database.UpdateUserParams{
		ID:             user,
		Email:          params.Email,
		HashedPassword: hash,
	}

	result, err := cfg.db.UpdateUser(r.Context(), newUserInfo)
	if err != nil {
		responseJson := returnError{Error: "Error updating user"}
		respondWithJSON(w, 500, responseJson)
		return
	}
	result.HashedPassword = ""
	respondWithJSON(w, 200, result)
}

func (cfg *apiConfig) usersHandler(w http.ResponseWriter, r *http.Request) {
	// registers a user in the db
	params := struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{}

	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		responseJson := returnError{Error: "Error decoding user params"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	hash, err := auth.HashPassword(params.Password)
	if err != nil {
		responseJson := returnError{Error: "Error hashing password"}
		respondWithJSON(w, 500, responseJson)
		return
	}

	newUser := database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hash,
	}

	result, err := cfg.db.CreateUser(r.Context(), newUser)
	if err != nil {
		responseJson := returnError{Error: "Error creating user"}
		respondWithJSON(w, 500, responseJson)
		return
	}
	result.HashedPassword = ""
	respondWithJSON(w, 201, result)
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) hitsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	html := `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>
	`

	hits := cfg.fileserverHits.Load()
	msg := fmt.Appendf(nil, html, hits)

	w.Write(msg)
}

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(403)
		w.Write([]byte("Forbidden"))
		return
	}

	err := cfg.db.DeleteUsers(r.Context())
	if err != nil {
		responseJson := returnError{Error: "Error deleting users"}
		respondWithJSON(w, 500, responseJson)
		return
	}
	cfg.fileserverHits.Store(0)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
