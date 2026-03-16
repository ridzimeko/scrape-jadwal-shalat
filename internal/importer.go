package internal

import (
	"database/sql"
	"fmt"
)

func ImportPrayerSchedule(db *sql.DB, city, province, url string) error {
	items, err := FetchPrayerSchedule(url)
	if err != nil {
		return err
	}

	for _, item := range items {
		record := PrayerTime{
			Province: province,
			City:     city,
			Date:     item.Date,
			Imsak:    item.Imsak,
			Subuh:    item.Subuh,
			Terbit:   item.Terbit,
			Dzuhur:   item.Dzuhur,
			Ashar:    item.Ashar,
			Maghrib:  item.Maghrib,
			Isya:     item.Isya,
		}

		if err := InsertPrayerTime(db, record); err != nil {
			return fmt.Errorf("failed insert for %s %s: %w", city, item.Date, err)
		}
	}

	return nil
}
