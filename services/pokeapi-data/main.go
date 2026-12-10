package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	MaxBodySize = 10 * 1024
	Port        = ":443"
	CertFile    = "/run/secrets/tls_cert"
	KeyFile     = "/run/secrets/tls_key"
)

var (
	authServiceURL = os.Getenv("AUTH_URL")
	httpClient     = &http.Client{Timeout: 5 * time.Second}
)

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

func ValidateAccessToken(tokenString string) (string, error) {
	req, err := http.NewRequest("GET", authServiceURL+"/verify", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+tokenString) //

	// Enviar la solicitud al servicio de autenticación, recieviendo la respuesta
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Si no es 200 OK, se retorna un error indicando que el token es inválido o expirado.
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("invalid or expired token")
	}

	// Si es 200 OK, se decodifica el JSON y se retorna el username
	var result struct {
		Username string `json:"username"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.Username == "" {
		return "", errors.New("invalid auth response")
	}
	return result.Username, nil
}

func main() {
	if authServiceURL == "" {
		log.Fatal("AUTH_URL environment variable is required")
	}

	// Configurar el enrutador
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user/{user}/pokedex", handleListPokedex)
	mux.HandleFunc("GET /user/{user}/pokedex/{dex}", handleGetPokemon)
	mux.HandleFunc("PUT /user/{user}/pokedex/{dex}", handlePutPokemon)
	mux.HandleFunc("DELETE /user/{user}/pokedex/{dex}", handleDeletePokemon)

	// Manejar rutas no encontradas
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})

	// Inicia el servidor HTTPS con limitación de tamaño de cuerpo
	fmt.Printf("pokeapi-data escuchando en HTTPS %s (auth en %s)\n", Port, authServiceURL)
	log.Fatal(http.ListenAndServeTLS(Port, CertFile, KeyFile, limitBodyMiddleware(mux)))
}
