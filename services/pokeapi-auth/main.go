package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	MaxBodySize = 10 * 1024
	Port        = ":8443"
	CertFile    = "/certs/pokeapi-auth.crt"
	KeyFile     = "/certs/pokeapi-auth.key"
)

var (
	userStore     *UserStore
	loginLimiter  = NewRateLimiter(5, 5*time.Minute, 5*time.Minute)
	signupLimiter = NewRateLimiter(5, 1*time.Minute, 2*time.Minute)
)

type CredentialsRequest struct {
	Username *string `json:"username"`
	Password *string `json:"password"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func getClientIP(r *http.Request) string {
	// Si viene reenviado por el broker, podemos usar X-Forwarded-For si existe
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return strings.Split(fwd, ",")[0]
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func decodeStrictJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("unexpected extra JSON data")
	}
	return nil
}

func limitBodyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, MaxBodySize)
		next.ServeHTTP(w, r)
	})
}

func handleSignup(w http.ResponseWriter, r *http.Request) {
	clientIP := getClientIP(r)
	if signupLimiter.IsBlocked(clientIP) {
		writeError(w, http.StatusTooManyRequests, "too many signup attempts, try again later")
		return
	}
	signupLimiter.RegisterAttempt(clientIP)

	var req CredentialsRequest
	if err := decodeStrictJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.Username == nil || req.Password == nil || *req.Password == "" {
		writeError(w, http.StatusBadRequest, "missing required fields")
		return
	}
	if !usernameRegex.MatchString(*req.Username) {
		writeError(w, http.StatusUnprocessableEntity, "invalid username format")
		return
	}
	if err := userStore.CreateUser(*req.Username, *req.Password); err != nil {
		writeError(w, http.StatusConflict, "username already exists")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"username": *req.Username})
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	var req CredentialsRequest
	if err := decodeStrictJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.Username == nil || req.Password == nil || strings.TrimSpace(*req.Username) == "" || *req.Password == "" {
		writeError(w, http.StatusBadRequest, "missing required fields")
		return
	}

	username := *req.Username
	if loginLimiter.IsBlocked(username) {
		writeError(w, http.StatusTooManyRequests, "too many failed login attempts, account temporarily locked")
		return
	}
	if !userStore.VerifyCredentials(username, *req.Password) {
		loginLimiter.RegisterAttempt(username)
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	loginLimiter.Reset(username)
	token, err := GenerateAccessToken(username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

// Endpoint interno para que pokeapi-data valide el token JWT
func handleVerify(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		writeError(w, http.StatusUnauthorized, "missing or malformed authorization header")
		return
	}
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	username, err := ValidateAccessToken(tokenStr)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": username})
}

func main() {
	userStore = NewUserStore()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /signup", handleSignup)
	mux.HandleFunc("POST /login", handleLogin)
	mux.HandleFunc("GET /verify", handleVerify)

	fmt.Printf("pokeapi-auth escuchando en HTTPS %s\n", Port)
	log.Fatal(http.ListenAndServeTLS(Port, CertFile, KeyFile, limitBodyMiddleware(mux)))
}
