package internal

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	createTableQuery := `
	CREATE TABLE IF NOT EXISTS prayer_times (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		province TEXT NOT NULL,
		city TEXT NOT NULL,
		date TEXT NOT NULL,
		imsak TEXT,
		subuh TEXT,
		terbit TEXT,
		dhuha TEXT,
		dzuhur TEXT,
		ashar TEXT,
		maghrib TEXT,
		isya TEXT,
		UNIQUE(city, date)
	);
	`

	_, err = db.Exec(createTableQuery)
	if err != nil {
		return nil, fmt.Errorf("Failed to create table %w", err)
	}

	return db, nil
}

func InsertPrayerTime(db *sql.DB, p PrayerTime) error {
	query := `
	INSERT OR IGNORE INTO prayer_times (
		province, city, date, imsak, subuh, terbit, dhuha, dzuhur, ashar, maghrib, isya
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := db.Exec(
		query,
		p.Province,
		p.City,
		p.Date,
		p.Imsak,
		p.Subuh,
		p.Terbit,
		p.Dzuhur,
		p.Ashar,
		p.Maghrib,
		p.Isya,
	)

	return err
}
