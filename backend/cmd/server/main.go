// Servidor de matriz-conocimiento.
//
// Variables de entorno:
//
//	HOST, PORT      dónde escucha (127.0.0.1:8080 por defecto: no tiene login)
//	DATA_FILE       archivo JSON (data/matriz.json; "-" = solo memoria)
//	DEMO=true       si la matriz está vacía, carga un equipo ficticio
//	EDIT_TOKEN      si está definido, para modificar hay que ingresar esta clave
//	READ_ONLY=true  nadie puede modificar
//	STATIC_DIR      front compilado (../frontend/dist)
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"matriz-conocimiento/internal/api"
	"matriz-conocimiento/internal/demo"
	"matriz-conocimiento/internal/store"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	if err := run(); err != nil {
		slog.Error("matriz-conocimiento", "err", err)
		os.Exit(1)
	}
}

func run() error {
	path := env("DATA_FILE", "data/matriz.json")
	if path == "-" {
		path = ""
	}
	st, err := store.Open(path)
	if err != nil {
		return err
	}
	if os.Getenv("DEMO") == "true" {
		if err := demo.Seed(st, time.Now()); err != nil {
			return err
		}
	}
	tok := os.Getenv("EDIT_TOKEN")
	if tok != "" && len(tok) < 12 {
		return errors.New("EDIT_TOKEN tiene que tener al menos 12 caracteres")
	}
	srv := &api.Server{Store: st, EditToken: tok, ReadOnly: os.Getenv("READ_ONLY") == "true"}
	addr := net.JoinHostPort(env("HOST", "127.0.0.1"), env("PORT", "8080"))
	hs := &http.Server{Addr: addr, Handler: srv.Handler(env("STATIC_DIR", "../frontend/dist")), ReadHeaderTimeout: 10 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sc, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = hs.Shutdown(sc)
	}()
	slog.Info("matriz-conocimiento escuchando", "addr", "http://"+addr)
	if err := hs.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
