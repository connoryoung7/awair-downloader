package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/connoryoung/awair-downloader/internal/domain"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresStore struct {
	db *sql.DB
}

// OpenPostgres connects to PostgreSQL using a connection URL such as
// postgres://user:pass@localhost:5432/awair?sslmode=disable and ensures the
// readings table exists.
func OpenPostgres(url string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect db: %w", err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS readings (
		id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		timestamp   TIMESTAMPTZ UNIQUE NOT NULL,
		score       DOUBLE PRECISION,
		temp        DOUBLE PRECISION,
		temp_index  INTEGER,
		humid       DOUBLE PRECISION,
		humid_index INTEGER,
		co2         DOUBLE PRECISION,
		co2_index   INTEGER,
		voc         DOUBLE PRECISION,
		voc_index   INTEGER,
		pm25        DOUBLE PRECISION,
		pm25_index  INTEGER
	)`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}

	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Close() error {
	return s.db.Close()
}

func (s *PostgresStore) LatestTimestamp() (time.Time, error) {
	var ts sql.NullTime
	if err := s.db.QueryRow(`SELECT MAX(timestamp) FROM readings`).Scan(&ts); err != nil {
		return time.Time{}, err
	}
	return ts.Time, nil
}

func (s *PostgresStore) InsertReading(r domain.Reading) error {
	_, err := s.db.Exec(
		`INSERT INTO readings
			(timestamp, score, temp, temp_index, humid, humid_index, co2, co2_index, voc, voc_index, pm25, pm25_index)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		 ON CONFLICT (timestamp) DO NOTHING`,
		r.Timestamp.UTC(),
		r.Score,
		r.Temp.Value, r.Temp.Index,
		r.Humidity.Value, r.Humidity.Index,
		r.CO2.Value, r.CO2.Index,
		r.VOC.Value, r.VOC.Index,
		r.PM25.Value, r.PM25.Index,
	)
	return err
}

var _ domain.ReadingRepository = (*PostgresStore)(nil)
