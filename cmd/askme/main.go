// Befehl askme startet den Dienst von ask me: MCP-Connector unter /mcp und
// die Seite für den Link-Weg unter /ask.
//
// Umgebung: PORT (Standard 8080), ASK_PUBLIC_URL (öffentliche Adresse, sonst
// aus der Anfrage), ASK_RATE_PER_MINUTE (Anfragen je IP und Minute an /mcp,
// Standard 120, 0 schaltet ab), RAILWAY_GIT_COMMIT_SHA (Commit des Builds,
// falls nicht beim Bauen eingetragen), ASK_OPENAI_APPS_CHALLENGE (Token für
// den Domain-Nachweis von OpenAI; leer: 404).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/LeonNonnast/ask_me/internal/web"
)

// version setzt der Build per -ldflags "-X main.version=…".
var version = "dev"

// commit ist der Git-Commit des Builds (-X main.commit=…); die Seiten und
// /healthz zeigen ihn, damit sich der Live-Stand mit dem Code vergleichen lässt.
var commit = ""

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	rate := 120
	if v := os.Getenv("ASK_RATE_PER_MINUTE"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			logger.Fatalf("ASK_RATE_PER_MINUTE: keine Zahl ≥ 0: %q", v)
		}
		rate = n
	}
	if commit == "" {
		commit = os.Getenv("RAILWAY_GIT_COMMIT_SHA")
	}
	h, err := web.Handler(web.Config{
		Version:       version,
		Commit:        commit,
		BaseURL:       os.Getenv("ASK_PUBLIC_URL"),
		RatePerMinute: rate,
		Logger:        logger,

		OpenAIChallenge: os.Getenv("ASK_OPENAI_APPS_CHALLENGE"),
	})
	if err != nil {
		logger.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	logger.Printf("ask me %s (Commit %s) hört auf :%s", version, commit, port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal(err)
	}
}
