package main

import (
	"fmt"
	"log"
	"prayer-scraper/internal"
)

func main() {
	db, err := internal.InitDB("data.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	apiUrl := "example.com"
	err = internal.ImportPrayerSchedule(db, "Madiun", "Jawa Timur", apiUrl)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Import selesai!")
}
