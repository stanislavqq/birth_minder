package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/stanislavqq/birth_minder/internal/model/bevent"
	"github.com/stanislavqq/birth_minder/internal/personstore"
)

func (s *Server) handleListPersons(w http.ResponseWriter, r *http.Request) {
	persons, err := s.store.GetPersonAll()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "не удалось получить список")
		return
	}

	s.writeJSON(w, http.StatusOK, persons)
}

func (s *Server) handleGetPerson(w http.ResponseWriter, r *http.Request) {
	id, ok := s.parseID(w, r)
	if !ok {
		return
	}

	person, err := s.store.GetPerson(id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	s.writeJSON(w, http.StatusOK, person)
}

func (s *Server) handleCreatePerson(w http.ResponseWriter, r *http.Request) {
	person, ok := s.decodePerson(w, r)
	if !ok {
		return
	}

	id, err := s.store.CreatePerson(person)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "не удалось создать запись")
		return
	}

	created, err := s.store.GetPerson(id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	s.writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdatePerson(w http.ResponseWriter, r *http.Request) {
	id, ok := s.parseID(w, r)
	if !ok {
		return
	}

	person, ok := s.decodePerson(w, r)
	if !ok {
		return
	}
	person.ID = int32(id)

	if err := s.store.UpdatePerson(person); err != nil {
		s.writeStoreError(w, err)
		return
	}

	updated, err := s.store.GetPerson(id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	s.writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeletePerson(w http.ResponseWriter, r *http.Request) {
	id, ok := s.parseID(w, r)
	if !ok {
		return
	}

	if err := s.store.DeletePerson(id); err != nil {
		s.writeStoreError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) decodePerson(w http.ResponseWriter, r *http.Request) (bevent.BirthEvent, bool) {
	var person bevent.BirthEvent
	if err := json.NewDecoder(r.Body).Decode(&person); err != nil {
		s.writeError(w, http.StatusBadRequest, "некорректный json")
		return bevent.BirthEvent{}, false
	}

	if err := validatePerson(person); err != nil {
		s.writeError(w, http.StatusBadRequest, err.Error())
		return bevent.BirthEvent{}, false
	}

	return person, true
}

func validatePerson(person bevent.BirthEvent) error {
	if strings.TrimSpace(person.FirstName) == "" {
		return errors.New("first_name обязателен")
	}
	if strings.TrimSpace(person.LastName) == "" {
		return errors.New("last_name обязателен")
	}
	if person.Day < 1 || person.Day > 31 {
		return errors.New("day должен быть от 1 до 31")
	}
	if person.Month < 1 || person.Month > 12 {
		return errors.New("month должен быть от 1 до 12")
	}
	if person.Year.Valid && person.Year.Int32 < 0 {
		return errors.New("year должен быть неотрицательным")
	}

	return nil
}

func (s *Server) parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	rawID := mux.Vars(r)["id"]
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		s.writeError(w, http.StatusBadRequest, "некорректный id")
		return 0, false
	}
	return id, true
}

func (s *Server) writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, personstore.ErrNotFound) {
		s.writeError(w, http.StatusNotFound, "запись не найдена")
		return
	}
	s.writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		s.logger.Error().Err(err).Msg("Не удалось записать json ответ")
	}
}

func (s *Server) writeError(w http.ResponseWriter, status int, message string) {
	s.writeJSON(w, status, map[string]string{"error": message})
}
