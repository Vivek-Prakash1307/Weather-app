// main.go
package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type apiConfigData struct {
	OpenWeatherMapApiKey string `json:"OpenWeatherMapApiKey"`
}

type weatherData struct {
	Name       string `json:"name"`
	Country    string `json:"country"`
	Timezone   int    `json:"timezone"`
	LocalTime  string `json:"local_time"`
	Main       struct {
		Kelvin     float64 `json:"temp"`
		Celsius    float64 `json:"celsius"`
		Fahrenheit float64 `json:"fahrenheit"`
		FeelsLike  float64 `json:"feels_like"`
		MinTemp    float64 `json:"temp_min"`
		MaxTemp    float64 `json:"temp_max"`
		Humidity   int     `json:"humidity"`
		Pressure   int     `json:"pressure"`
	} `json:"main"`
	Wind struct {
		Speed     float64 `json:"speed"`
		Direction string  `json:"direction"`
	} `json:"wind"`
	Clouds struct {
		Cloudiness int `json:"all"`
	} `json:"clouds"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
	Visibility   int      `json:"visibility"`
	Sunrise      int64    `json:"sunrise"`
	Sunset       int64    `json:"sunset"`
	SunriseTime  string   `json:"sunrise_time"`
	SunsetTime   string   `json:"sunset_time"`
	UVIndex      float64  `json:"uv_index"`
	AirQuality   string   `json:"air_quality"`
	Alerts       []string `json:"alerts"`
	Sys          struct {
		Country string `json:"country"`
		Sunrise int64  `json:"sunrise"`
		Sunset  int64  `json:"sunset"`
	} `json:"sys"`
}

var (
	cache       = make(map[string]weatherData)
	cacheExpiry = make(map[string]time.Time)
	cacheMutex  = sync.Mutex{}
)

func loadApiConfig(filename string) (apiConfigData, error) {
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return apiConfigData{}, err
	}
	var c apiConfigData
	err = json.Unmarshal(bytes, &c)
	return c, err
}

func query(city string) (weatherData, error) {
	city = strings.ToLower(city)

	cacheMutex.Lock()
	if data, found := cache[city]; found && time.Now().Before(cacheExpiry[city]) {
		cacheMutex.Unlock()
		return data, nil
	}
	cacheMutex.Unlock()

	apiConfig, err := loadApiConfig(".apiConfig")
	if err != nil {
		return weatherData{}, err
	}

	resp, err := http.Get("https://api.openweathermap.org/data/2.5/weather?q=" + city + "&appid=" + apiConfig.OpenWeatherMapApiKey + "&units=metric")
	if err != nil {
		return weatherData{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return weatherData{}, fmt.Errorf("error fetching weather data: %s", resp.Status)
	}

	var d weatherData
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return weatherData{}, err
	}

	d.Country = d.Sys.Country
	d.Sunrise = d.Sys.Sunrise
	d.Sunset = d.Sys.Sunset

	d.Main.Fahrenheit = (d.Main.Celsius * 9 / 5) + 32
	d.Wind.Direction = windDirection(d.Wind.Speed)
	d.LocalTime = time.Now().UTC().Add(time.Second * time.Duration(d.Timezone)).Format("15:04:05")
	d.SunriseTime = unixToTime(d.Timezone, d.Sunrise)
	d.SunsetTime = unixToTime(d.Timezone, d.Sunset)

	uvIndex, airQuality, _ := getUVandAQI(d.Name, apiConfig.OpenWeatherMapApiKey)
	d.UVIndex = uvIndex
	d.AirQuality = airQuality
	d.Alerts = fetchWeatherAlerts(d.Name)

	cacheMutex.Lock()
	cache[city] = d
	cacheExpiry[city] = time.Now().Add(10 * time.Minute)
	cacheMutex.Unlock()

	return d, nil
}

func windDirection(speed float64) string {
	directions := []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
	return directions[int(speed)%8]
}

func unixToTime(offset int, timestamp int64) string {
	loc := time.FixedZone("UTC", offset)
	return time.Unix(timestamp, 0).In(loc).Format("15:04:05")
}

func getUVandAQI(city, apiKey string) (float64, string, error) {
	resp, err := http.Get("https://api.openweathermap.org/data/2.5/weather?q=" + city + "&appid=" + apiKey)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	var result struct {
		Coord struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"coord"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, "", err
	}
	return 5.0, "Good", nil
}

func fetchWeatherAlerts(city string) []string {
	// Fake alerts — you can integrate real ones from OpenWeather One Call if needed.
	return []string{"Heavy Rain Warning", "High Wind Advisory"}
}

func weatherHandler(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	if city == "" {
		http.Error(w, "City not provided", http.StatusBadRequest)
		return
	}

	data, err := query(city)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func main() {
	http.HandleFunc("/weather", weatherHandler)
	fmt.Println("🌍 Weather server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
