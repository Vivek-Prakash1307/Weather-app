package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Configuration structure
type apiConfigData struct {
	OpenWeatherMapApiKey string `json:"OpenWeatherMapApiKey"`
}

// OpenWeatherMap API response structures
type openWeatherResponse struct {
	Name  string `json:"name"`
	Coord struct {
		Lat float64 `json:"lat"`
		Lon float64 `json:"lon"`
	} `json:"coord"`
	Weather []struct {
		Main        string `json:"main"`
		Description string `json:"description"`
		Icon        string `json:"icon"`
	} `json:"weather"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		TempMin   float64 `json:"temp_min"`
		TempMax   float64 `json:"temp_max"`
		Pressure  int     `json:"pressure"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`
	Visibility int `json:"visibility"`
	Wind       struct {
		Speed float64 `json:"speed"`
		Deg   int     `json:"deg"`
	} `json:"wind"`
	Clouds struct {
		All int `json:"all"`
	} `json:"clouds"`
	Dt  int64 `json:"dt"`
	Sys struct {
		Type    int    `json:"type"`
		ID      int    `json:"id"`
		Country string `json:"country"`
		Sunrise int64  `json:"sunrise"`
		Sunset  int64  `json:"sunset"`
	} `json:"sys"`
	Timezone int `json:"timezone"`
}

type uvResponse struct {
	Value float64 `json:"value"`
}

type airQualityResponse struct {
	List []struct {
		Main struct {
			AQI int `json:"aqi"`
		} `json:"main"`
	} `json:"list"`
}

// Enhanced weather data structure for API response
type weatherData struct {
	Name      string `json:"name"`
	Country   string `json:"country"`
	Timezone  int    `json:"timezone"`
	LocalTime string `json:"local_time"`
	Main      struct {
		Kelvin     float64 `json:"temp_kelvin"`
		Celsius    float64 `json:"temp_celsius"`
		Fahrenheit float64 `json:"temp_fahrenheit"`
		FeelsLike  struct {
			Kelvin     float64 `json:"kelvin"`
			Celsius    float64 `json:"celsius"`
			Fahrenheit float64 `json:"fahrenheit"`
		} `json:"feels_like"`
		MinTemp struct {
			Kelvin     float64 `json:"kelvin"`
			Celsius    float64 `json:"celsius"`
			Fahrenheit float64 `json:"fahrenheit"`
		} `json:"temp_min"`
		MaxTemp struct {
			Kelvin     float64 `json:"kelvin"`
			Celsius    float64 `json:"celsius"`
			Fahrenheit float64 `json:"fahrenheit"`
		} `json:"temp_max"`
		Humidity int `json:"humidity"`
		Pressure int `json:"pressure"`
	} `json:"main"`
	Wind struct {
		Speed     float64 `json:"speed_ms"`
		SpeedKmh  float64 `json:"speed_kmh"`
		Direction string  `json:"direction"`
		Degrees   int     `json:"degrees"`
	} `json:"wind"`
	Clouds struct {
		Cloudiness int `json:"all"`
	} `json:"clouds"`
	Weather []struct {
		Main        string `json:"main"`
		Description string `json:"description"`
		Icon        string `json:"icon"`
	} `json:"weather"`
	Visibility  int     `json:"visibility_meters"`
	Sunrise     int64   `json:"sunrise"`
	Sunset      int64   `json:"sunset"`
	SunriseTime string  `json:"sunrise_time"`
	SunsetTime  string  `json:"sunset_time"`
	UVIndex     float64 `json:"uv_index"`
	AirQuality  string  `json:"air_quality"`
	AQI         int     `json:"aqi"`
	Coordinates struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"coordinates"`
	LastUpdated string `json:"last_updated"`
}

// Cache with mutex for thread safety
var (
	cache       = make(map[string]weatherData)
	cacheExpiry = make(map[string]time.Time)
	cacheMutex  = sync.RWMutex{}
	cacheTime   = 10 * time.Minute
)

// Load API configuration from file
func loadApiConfig(filename string) (apiConfigData, error) {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return apiConfigData{}, fmt.Errorf("config file '%s' not found. Please create it with your OpenWeatherMap API key", filename)
	}

	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return apiConfigData{}, fmt.Errorf("failed to read config file: %v", err)
	}

	var config apiConfigData
	if err := json.Unmarshal(bytes, &config); err != nil {
		return apiConfigData{}, fmt.Errorf("failed to parse config file: %v", err)
	}

	if config.OpenWeatherMapApiKey == "" {
		return apiConfigData{}, fmt.Errorf("OpenWeatherMapApiKey is empty in config file")
	}

	return config, nil
}

// Convert wind degrees to direction
func windDirection(degrees int) string {
	directions := []string{
		"N", "NNE", "NE", "ENE",
		"E", "ESE", "SE", "SSE",
		"S", "SSW", "SW", "WSW",
		"W", "WNW", "NW", "NNW",
	}

	// Normalize degrees to 0-360 range
	degrees = degrees % 360
	if degrees < 0 {
		degrees += 360
	}

	// Each direction covers 22.5 degrees
	index := int((float64(degrees)+11.25)/22.5) % 16
	return directions[index]
}

// Convert Unix timestamp to local time string
func unixToTime(timezoneOffset int, timestamp int64) string {
	// Create location with offset
	location := time.FixedZone("Local", timezoneOffset)
	return time.Unix(timestamp, 0).In(location).Format("15:04:05")
}

// Convert Celsius to Kelvin and Fahrenheit
func convertTemperatures(celsius float64) (kelvin, fahrenheit float64) {
	kelvin = celsius + 273.15
	fahrenheit = (celsius * 9 / 5) + 32
	return kelvin, fahrenheit
}

// Get UV Index from OpenWeatherMap
func getUVIndex(lat, lon float64, apiKey string) (float64, error) {
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/uvi?lat=%f&lon=%f&appid=%s", lat, lon, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("UV API returned status: %s", resp.Status)
	}

	var uvData uvResponse
	if err := json.NewDecoder(resp.Body).Decode(&uvData); err != nil {
		return 0, err
	}

	return uvData.Value, nil
}

// Get Air Quality Index from OpenWeatherMap
func getAirQuality(lat, lon float64, apiKey string) (int, string, error) {
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/air_pollution?lat=%f&lon=%f&appid=%s", lat, lon, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, "", fmt.Errorf("Air Quality API returned status: %s", resp.Status)
	}

	var aqData airQualityResponse
	if err := json.NewDecoder(resp.Body).Decode(&aqData); err != nil {
		return 0, "", err
	}

	if len(aqData.List) == 0 {
		return 0, "Unknown", nil
	}

	aqi := aqData.List[0].Main.AQI
	var quality string
	switch aqi {
	case 1:
		quality = "Good"
	case 2:
		quality = "Fair"
	case 3:
		quality = "Moderate"
	case 4:
		quality = "Poor"
	case 5:
		quality = "Very Poor"
	default:
		quality = "Unknown"
	}

	return aqi, quality, nil
}

// Main query function to get weather data
func query(city string) (weatherData, error) {
	city = strings.ToLower(strings.TrimSpace(city))

	if city == "" {
		return weatherData{}, fmt.Errorf("city name cannot be empty")
	}

	// Check cache first
	cacheMutex.RLock()
	if data, found := cache[city]; found && time.Now().Before(cacheExpiry[city]) {
		cacheMutex.RUnlock()
		log.Printf("Cache hit for city: %s", city)
		return data, nil
	}
	cacheMutex.RUnlock()

	log.Printf("Fetching weather data for city: %s", city)

	// Load API configuration
	apiConfig, err := loadApiConfig(".apiConfig")
	if err != nil {
		return weatherData{}, fmt.Errorf("config error: %v", err)
	}

	// Fetch weather data from OpenWeatherMap
	encodedCity := url.QueryEscape(city) // <-- encode spaces & special characters
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", encodedCity, apiConfig.OpenWeatherMapApiKey)

	resp, err := http.Get(url)
	if err != nil {
		return weatherData{}, fmt.Errorf("failed to fetch weather data: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return weatherData{}, fmt.Errorf("city '%s' not found", city)
	} else if resp.StatusCode != http.StatusOK {
		return weatherData{}, fmt.Errorf("weather API returned status: %s", resp.Status)
	}

	var apiResponse openWeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return weatherData{}, fmt.Errorf("failed to parse weather data: %v", err)
	}

	// Create our enhanced weather data structure
	var data weatherData

	// Basic info
	data.Name = apiResponse.Name
	data.Country = apiResponse.Sys.Country
	data.Timezone = apiResponse.Timezone
	data.Coordinates.Latitude = apiResponse.Coord.Lat
	data.Coordinates.Longitude = apiResponse.Coord.Lon

	// Time calculations
	location := time.FixedZone("Local", apiResponse.Timezone)
	data.LocalTime = time.Now().In(location).Format("15:04:05 MST")
	data.Sunrise = apiResponse.Sys.Sunrise
	data.Sunset = apiResponse.Sys.Sunset
	data.SunriseTime = unixToTime(apiResponse.Timezone, apiResponse.Sys.Sunrise)
	data.SunsetTime = unixToTime(apiResponse.Timezone, apiResponse.Sys.Sunset)

	// Temperature conversions
	celsius := apiResponse.Main.Temp
	kelvin, fahrenheit := convertTemperatures(celsius)

	data.Main.Celsius = celsius
	data.Main.Kelvin = kelvin
	data.Main.Fahrenheit = fahrenheit

	// Feels like temperature
	feelsLikeKelvin, feelsLikeFahrenheit := convertTemperatures(apiResponse.Main.FeelsLike)
	data.Main.FeelsLike.Celsius = apiResponse.Main.FeelsLike
	data.Main.FeelsLike.Kelvin = feelsLikeKelvin
	data.Main.FeelsLike.Fahrenheit = feelsLikeFahrenheit

	// Min temperature
	minKelvin, minFahrenheit := convertTemperatures(apiResponse.Main.TempMin)
	data.Main.MinTemp.Celsius = apiResponse.Main.TempMin
	data.Main.MinTemp.Kelvin = minKelvin
	data.Main.MinTemp.Fahrenheit = minFahrenheit

	// Max temperature
	maxKelvin, maxFahrenheit := convertTemperatures(apiResponse.Main.TempMax)
	data.Main.MaxTemp.Celsius = apiResponse.Main.TempMax
	data.Main.MaxTemp.Kelvin = maxKelvin
	data.Main.MaxTemp.Fahrenheit = maxFahrenheit

	// Other main data
	data.Main.Humidity = apiResponse.Main.Humidity
	data.Main.Pressure = apiResponse.Main.Pressure

	// Wind data
	data.Wind.Speed = apiResponse.Wind.Speed
	data.Wind.SpeedKmh = apiResponse.Wind.Speed * 3.6 // Convert m/s to km/h
	data.Wind.Degrees = apiResponse.Wind.Deg
	data.Wind.Direction = windDirection(apiResponse.Wind.Deg)

	// Other data
	data.Clouds.Cloudiness = apiResponse.Clouds.All
	data.Weather = make([]struct {
		Main        string `json:"main"`
		Description string `json:"description"`
		Icon        string `json:"icon"`
	}, len(apiResponse.Weather))

	for i, w := range apiResponse.Weather {
		data.Weather[i].Main = w.Main
		data.Weather[i].Description = w.Description
		data.Weather[i].Icon = w.Icon
	}

	data.Visibility = apiResponse.Visibility
	data.LastUpdated = time.Now().Format("2006-01-02 15:04:05 MST")

	// Fetch UV Index and Air Quality (with error handling)
	uvIndex, err := getUVIndex(apiResponse.Coord.Lat, apiResponse.Coord.Lon, apiConfig.OpenWeatherMapApiKey)
	if err != nil {
		log.Printf("Warning: Failed to get UV index: %v", err)
		data.UVIndex = -1 // Indicate unavailable
	} else {
		data.UVIndex = uvIndex
	}

	aqi, airQuality, err := getAirQuality(apiResponse.Coord.Lat, apiResponse.Coord.Lon, apiConfig.OpenWeatherMapApiKey)
	if err != nil {
		log.Printf("Warning: Failed to get air quality: %v", err)
		data.AQI = -1
		data.AirQuality = "Unknown"
	} else {
		data.AQI = aqi
		data.AirQuality = airQuality
	}

	// Cache the result
	cacheMutex.Lock()
	cache[city] = data
	cacheExpiry[city] = time.Now().Add(cacheTime)
	cacheMutex.Unlock()

	log.Printf("Successfully fetched and cached weather data for: %s", data.Name)
	return data, nil
}

// Weather endpoint handler
func weatherHandler(w http.ResponseWriter, r *http.Request) {
	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	city := r.URL.Query().Get("city")
	if city == "" {
		http.Error(w, `{"error": "City parameter is required. Usage: /weather?city=CityName"}`, http.StatusBadRequest)
		return
	}

	data, err := query(city)
	if err != nil {
		log.Printf("Error fetching weather for '%s': %v", city, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}

// Health check endpoint
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"cache_entries": func() int {
			cacheMutex.RLock()
			defer cacheMutex.RUnlock()
			return len(cache)
		}(),
	})
}

// Cache status endpoint
func cacheHandler(w http.ResponseWriter, r *http.Request) {
	cacheMutex.RLock()
	defer cacheMutex.RUnlock()

	cacheInfo := make(map[string]interface{})
	cacheInfo["total_entries"] = len(cache)
	cacheInfo["entries"] = make(map[string]string)

	for city, expiry := range cacheExpiry {
		if time.Now().Before(expiry) {
			cacheInfo["entries"].(map[string]string)[city] = expiry.Format("2006-01-02 15:04:05")
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cacheInfo)
}

// Root endpoint with API documentation
func rootHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>Weather API Server</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background-color: #f5f5f5; }
        .container { background: white; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        h1 { color: #2c3e50; }
        .endpoint { background: #f8f9fa; padding: 15px; margin: 10px 0; border-left: 4px solid #007bff; }
        code { background: #e9ecef; padding: 2px 6px; border-radius: 3px; }
        .example { background: #d4edda; padding: 10px; border-radius: 5px; margin: 10px 0; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🌤️ Weather API Server</h1>
        <p>Welcome to the Weather API Server! This service provides detailed weather information for any city worldwide.</p>
        
        <h2>Available Endpoints:</h2>
        
        <div class="endpoint">
            <h3>GET /weather?city={cityname}</h3>
            <p>Get detailed weather information for a specific city.</p>
            <div class="example">
                <strong>Example:</strong> <code>/weather?city=London</code>
            </div>
        </div>
        
        <div class="endpoint">
            <h3>GET /health</h3>
            <p>Check the health status of the API server.</p>
        </div>
        
        <div class="endpoint">
            <h3>GET /cache</h3>
            <p>View current cache status and entries.</p>
        </div>
        
        <h2>Sample Response:</h2>
        <pre style="background: #f8f9fa; padding: 15px; border-radius: 5px; overflow-x: auto;">
{
  "name": "London",
  "country": "GB",
  "main": {
    "temp_celsius": 18.5,
    "temp_fahrenheit": 65.3,
    "humidity": 65
  },
  "weather": [
    {
      "main": "Clouds",
      "description": "scattered clouds"
    }
  ],
  "wind": {
    "speed_ms": 3.2,
    "direction": "SW"
  }
}
        </pre>
        
        <p><em>Server started at: ` + time.Now().Format("2006-01-02 15:04:05") + `</em></p>
    </div>
</body>
</html>`
	w.Write([]byte(html))
}

func main() {
	// Validate API configuration on startup
	_, err := loadApiConfig(".apiConfig")
	if err != nil {
		log.Fatalf("❌ Configuration error: %v", err)
	}
	log.Println("✅ Configuration loaded successfully")

	// Set up routes
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/weather", weatherHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/cache", cacheHandler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("🌍 Weather server starting on port %s...\n", port)
	fmt.Printf("📖 API Documentation: http://localhost:%s\n", port)
	fmt.Printf("🌤️  Test endpoint: http://localhost:%s/weather?city=London\n", port)
	fmt.Printf("❤️  Health check: http://localhost:%s/health\n", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}
