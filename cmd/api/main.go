package main

import (
	"log"
	"net/http"
	"os"

	"golang.org/x/time/rate"

	"github.com/orgs/classrooms-fmarquesfilho/lista5-6/internal/app"
)

func main() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-only-secret" // apenas para desenvolvimento
	}
	// 5 req/s por IP, com folga (burst) de 10 — só no /auth/login.
	handler := app.New(secret, rate.Limit(5), 10)

	addr := ":8080"
	log.Printf("API (in-memory) ouvindo em %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
