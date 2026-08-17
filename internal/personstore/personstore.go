package personstore

import (
	"database/sql"
	"errors"

	"github.com/rs/zerolog"
	"github.com/stanislavqq/birth_minder/internal/model/bevent"
)

var ErrNotFound = errors.New("person not found")

type PersonStore struct {
	db     *sql.DB
	logger zerolog.Logger
}

func New(db *sql.DB, logger zerolog.Logger) *PersonStore {
	return &PersonStore{
		db:     db,
		logger: logger,
	}
}

func (s *PersonStore) CreatePerson(person bevent.BirthEvent) (int64, error) {
	res, err := s.db.Exec(
		"INSERT INTO birth_list (firstname, lastname, day, month, year, comment) VALUES (?, ?, ?, ?, ?, ?)",
		person.FirstName, person.LastName, person.Day, person.Month, person.Year, person.Comment,
	)
	if err != nil {
		s.logger.Error().Err(err).Msg("Не удалось создать запись")
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		s.logger.Error().Err(err).Msg("Не удалось получить id созданной записи")
		return 0, err
	}

	return id, nil
}

func (s *PersonStore) GetPerson(id int64) (bevent.BirthEvent, error) {
	var person bevent.BirthEvent
	err := s.db.QueryRow(
		"SELECT id, firstname, lastname, day, month, year, comment FROM birth_list WHERE id = ?",
		id,
	).Scan(&person.ID, &person.FirstName, &person.LastName, &person.Day, &person.Month, &person.Year, &person.Comment)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return bevent.BirthEvent{}, ErrNotFound
		}
		s.logger.Error().Err(err).Int64("id", id).Msg("Не удалось получить запись")
		return bevent.BirthEvent{}, err
	}

	return person, nil
}

func (s *PersonStore) UpdatePerson(person bevent.BirthEvent) error {
	res, err := s.db.Exec(
		"UPDATE birth_list SET firstname = ?, lastname = ?, day = ?, month = ?, year = ?, comment = ? WHERE id = ?",
		person.FirstName, person.LastName, person.Day, person.Month, person.Year, person.Comment, person.ID,
	)
	if err != nil {
		s.logger.Error().Err(err).Int32("id", person.ID).Msg("Не удалось обновить запись")
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		s.logger.Error().Err(err).Int32("id", person.ID).Msg("Не удалось проверить результат обновления")
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *PersonStore) DeletePerson(id int64) error {
	res, err := s.db.Exec("DELETE FROM birth_list WHERE id = ?", id)
	if err != nil {
		s.logger.Error().Err(err).Int64("id", id).Msg("Не удалось удалить запись")
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		s.logger.Error().Err(err).Int64("id", id).Msg("Не удалось проверить результат удаления")
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *PersonStore) GetPersonAll() ([]bevent.BirthEvent, error) {
	rows, err := s.db.Query("SELECT id, firstname, lastname, day, month, year, comment FROM birth_list ORDER BY month, day")
	if err != nil {
		s.logger.Error().Err(err).Msg("Не удалось выполнить запрос на получение списка")
		return nil, err
	}
	defer rows.Close()

	result := make([]bevent.BirthEvent, 0)
	for rows.Next() {
		var person bevent.BirthEvent
		if err := rows.Scan(&person.ID, &person.FirstName, &person.LastName, &person.Day, &person.Month, &person.Year, &person.Comment); err != nil {
			s.logger.Error().Err(err).Msg("Не удалось конвертировать запись")
			return nil, err
		}
		result = append(result, person)
	}
	if err := rows.Err(); err != nil {
		s.logger.Error().Err(err).Msg("Ошибка чтения списка")
		return nil, err
	}

	return result, nil
}
