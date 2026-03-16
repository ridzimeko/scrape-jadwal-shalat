package internal

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ApiPrayerTimeItem struct {
	Date    string `json:"date"`
	Imsak   string `json:"imsak"`
	Subuh   string `json:"subuh"`
	Terbit  string `json:"terbit"`
	Dzuhur  string `json:"dhuzur"`
	Ashar   string `json:"ashar"`
	Maghrib string `json:"maghrib"`
	Isya    string `json:"isya"`
}

type ApiResponse struct {
	Data []ApiPrayerTimeItem `json:"data"`
}

func FetchPrayerSchedule(url string) ([]ApiPrayerTimeItem, error) {
	client := &http.Client{
		Timeout: 20 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("Failted to fetch API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result ApiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("Failed to decode response: %w", err)
	}

	return result.Data, err
}
