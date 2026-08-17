package server

import (
	"context"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"github.com/stanislavqq/birth_minder/internal/config"
	"github.com/stanislavqq/birth_minder/internal/personstore"
)

type Server struct {
	store  *personstore.PersonStore
	logger zerolog.Logger
}

func NewServer(store *personstore.PersonStore) *Server {
	return &Server{
		store: store,
	}
}

func (s *Server) Start(cfg *config.Config, ctx context.Context, logger zerolog.Logger) error {
	s.logger = logger

	r := mux.NewRouter()
	r.HandleFunc("/person", s.handleListPersons).Methods(http.MethodGet)
	r.HandleFunc("/person", s.handleCreatePerson).Methods(http.MethodPost)
	r.HandleFunc("/person/{id:[0-9]+}", s.handleGetPerson).Methods(http.MethodGet)
	r.HandleFunc("/person/{id:[0-9]+}", s.handleUpdatePerson).Methods(http.MethodPut)
	r.HandleFunc("/person/{id:[0-9]+}", s.handleDeletePerson).Methods(http.MethodDelete)

	logger.Info().Msg("Инициализация http сервера")
	srv := &http.Server{
		Handler:      withCORS(r),
		Addr:         "0.0.0.0:3333",
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("Ошибка запуска http сервера")
		}
	}()

	logger.Info().Msg("http сервер готов принимать запросы")
	return nil
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
