package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

const (
	Port     = ":443"
	CertFile = "/run/secrets/tls_cert"
	KeyFile  = "/run/secrets/tls_key"
)

// Escribe la respuesta JSON con el código de estado y el payload
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"service": "secure-pokeapi",
		"version": "1.0.0",
	})
}

func newReverseProxy(target string) *httputil.ReverseProxy {
	// Comprueba que la URL de AUTH_URL y DATA_URL estén definidas
	targetURL, err := url.Parse(target)
	if err != nil {
		log.Fatalf("invalid proxy target %s: %v", target, err)
	}
	// Manda las solicitudes al servicio de AUTH o DATA según la ruta
	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "upstream service unavailable"})
	}
	return proxy
}

func main() {
	authURL := os.Getenv("AUTH_URL")
	dataURL := os.Getenv("DATA_URL")
	if authURL == "" || dataURL == "" {
		log.Fatal("AUTH_URL and DATA_URL environment variables are required")
	}

	authProxy := newReverseProxy(authURL)
	dataProxy := newReverseProxy(dataURL)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /version", handleVersion)
	mux.Handle("POST /signup", authProxy)
	mux.Handle("POST /login", authProxy)
	mux.Handle("/user/", dataProxy)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	})

	fmt.Printf("pokeapi-broker escuchando en HTTPS %s\n", Port)
	log.Fatal(http.ListenAndServeTLS(Port, CertFile, KeyFile, mux))
}
