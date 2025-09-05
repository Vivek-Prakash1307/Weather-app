import React, { useState, useEffect } from 'react';

const API_BASE_URL = process.env.REACT_APP_API_BASE_URL || 'http://localhost:8080';

// same icon + flags mapping as you provided
const weatherIcons = {
  'clear sky': '☀️',
  'few clouds': '⛅',
  'scattered clouds': '☁️',
  'broken clouds': '☁️',
  'overcast clouds': '☁️',
  'shower rain': '🌦️',
  'rain': '🌧️',
  'thunderstorm': '⛈️',
  'snow': '❄️',
  'mist': '🌫️',
  'fog': '🌫️',
  'haze': '🌫️'
};

const countryFlags = {
  'GB': '🇬🇧', 'US': '🇺🇸', 'JP': '🇯🇵', 'FR': '🇫🇷',
  'IN': '🇮🇳', 'AU': '🇦🇺', 'DE': '🇩🇪', 'CA': '🇨🇦',
  'IT': '🇮🇹', 'ES': '🇪🇸', 'BR': '🇧🇷', 'RU': '🇷🇺'
};

function getWeatherIcon(description) {
  return weatherIcons[description.toLowerCase()] || '🌤️';
}

function getUVIndexColor(uv) {
  if (uv < 3) return '#00e400';
  if (uv < 6) return '#ffff00';
  if (uv < 8) return '#ff7e00';
  if (uv < 11) return '#ff0000';
  return '#b567a4';
}

function formatTemperature(temp) {
  return Math.round(temp * 10) / 10;
}

export default function App() {
  const [cityInput, setCityInput] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [data, setData] = useState(null);

  async function fetchWeatherData(city) {
    setLoading(true);
    setError('');
    try {
      const res = await fetch(`${API_BASE_URL}/weather?city=${encodeURIComponent(city)}`);
      const json = await res.json();
      if (!res.ok) {
        throw new Error(json.error || 'Failed to fetch');
      }
      setData(json);
    } catch (err) {
      console.error(err);
      setError(err.message || 'Unknown error');
      setData(null);
    } finally {
      setLoading(false);
    }
  }

  function handleSubmit(e) {
    e.preventDefault();
    const city = cityInput.trim();
    if (city) fetchWeatherData(city);
  }

  function searchCity(city) {
    setCityInput(city);
    fetchWeatherData(city);
  }

// check server health on load
useEffect(() => {
  fetch(`${API_BASE_URL}/health`)
    .then((r) => {
      if (!r.ok) {
        throw new Error(`Server responded with status ${r.status}`);
      }
      return r.json();
    })
    .then((h) => {
      console.log("✅ Server health:", h);
      setError(""); // clear error if server is healthy
    })
    .catch((err) => {
      console.error("❌ Health check failed:", err);
      setError("⚠️ Unable to verify server health. Please try again in a moment.");
    });
}, []);

  return (
    <div className="container">
      <div className="header">
        <h1>🌤️ Weather App</h1>
        <p>Get real-time weather information for any city worldwide</p>
      </div>

      <div className="search-container">
        <form className="search-form" onSubmit={handleSubmit}>
          <input
            type="text"
            id="cityInput"
            className="search-input"
            placeholder="Enter city name (e.g., London, New York, Tokyo)"
            value={cityInput}
            onChange={(e) => setCityInput(e.target.value)}
            required
          />
          <button type="submit" className="search-button" disabled={loading}>
            {loading ? 'Loading...' : '🔍 Get Weather'}
          </button>
        </form>

        <div className="quick-cities">
          <span style={{color: '#636e72', fontWeight: 'bold'}}>Quick search:</span>
          {['London','New York','Tokyo','Paris','Mumbai','Sydney'].map(c => (
            <div key={c} className="city-button" onClick={() => searchCity(c)}>{c}</div>
          ))}
        </div>
      </div>

      {error && <div id="errorMessage" className="error-message">{error}</div>}

      {loading && (
        <div id="loadingMessage" className="loading">
          <div className="loading-spinner" />
          Fetching weather data...
        </div>
      )}

      <div id="weatherCard" className={`weather-card ${data ? 'show' : ''}`}>
        {data && (
          <>
            <div className="city-header">
              <h2 className="city-name" id="cityName">{data.name}</h2>
              <span className="country-flag" id="countryFlag">{countryFlags[data.country] || '🌍'}</span>
            </div>

            <div className="main-weather">
              <div className="temperature-section">
                <div className="temperature-main" id="temperature">
                  {formatTemperature(data.main.temp_celsius)}°C
                </div>
                <div className="temperature-feels" id="feelsLike">
                  Feels like {formatTemperature(data.main.feels_like.celsius)}°C
                </div>
                <div style={{fontSize:14, color:'#636e72'}}>
                  Min: <span id="tempMin">{formatTemperature(data.main.temp_min.celsius)}°C</span> | Max: <span id="tempMax">{formatTemperature(data.main.temp_max.celsius)}°C</span>
                </div>
              </div>

              <div className="weather-description">
                <div className="weather-icon" id="weatherIcon">
                  {data.weather && data.weather.length > 0 ? getWeatherIcon(data.weather[0].description) : '🌤️'}
                </div>
                <div style={{fontWeight:'bold', marginBottom:5}} id="weatherMain">
                  {data.weather && data.weather.length > 0 ? data.weather[0].main : ''}
                </div>
                <div style={{color:'#636e72'}} id="weatherDescription">
                  {data.weather && data.weather.length > 0 ? (data.weather[0].description.charAt(0).toUpperCase() + data.weather[0].description.slice(1)) : ''}
                </div>
              </div>
            </div>

            <div className="details-grid">
              <div className="detail-item">
                <div className="detail-label">💨 Wind</div>
                <div className="detail-value" id="windInfo">{`${data.wind.speed_ms} m/s ${data.wind.direction} (${data.wind.speed_kmh.toFixed(1)} km/h)`}</div>
              </div>

              <div className="detail-item">
                <div className="detail-label">💧 Humidity</div>
                <div className="detail-value" id="humidity">{data.main.humidity}%</div>
              </div>

              <div className="detail-item">
                <div className="detail-label">🌡️ Pressure</div>
                <div className="detail-value" id="pressure">{data.main.pressure} hPa</div>
              </div>

              <div className="detail-item">
                <div className="detail-label">☁️ Cloudiness</div>
                <div className="detail-value" id="cloudiness">{data.clouds.all}%</div>
              </div>

              <div className="detail-item">
                <div className="detail-label">👁️ Visibility</div>
                <div className="detail-value" id="visibility">
                  {data.visibility_meters >= 1000 ? `${(data.visibility_meters / 1000).toFixed(1)} km` : `${data.visibility_meters} m`}
                </div>
              </div>

              <div className="detail-item">
                <div className="detail-label">☀️ UV Index</div>
                <div className="detail-value" id="uvIndex" style={{color: data.uv_index >= 0 ? getUVIndexColor(data.uv_index) : '#636e72', fontWeight: data.uv_index >= 0 ? 'bold' : 'normal'}}>
                  {data.uv_index >= 0 ? data.uv_index.toFixed(1) : 'N/A'}
                </div>
              </div>

              <div className="detail-item">
                <div className="detail-label">🌅 Sunrise</div>
                <div className="detail-value" id="sunrise">{data.sunrise_time}</div>
              </div>

              <div className="detail-item">
                <div className="detail-label">🌇 Sunset</div>
                <div className="detail-value" id="sunset">{data.sunset_time}</div>
              </div>

              <div className="detail-item">
                <div className="detail-label">🌬️ Air Quality</div>
                <div className="detail-value" id="airQuality">{data.aqi >= 0 ? `${data.air_quality} (${data.aqi})` : 'N/A'}</div>
              </div>

              <div className="detail-item">
                <div className="detail-label">🕐 Local Time</div>
                <div className="detail-value" id="localTime">{data.local_time}</div>
              </div>
            </div>
          </>
        )}
      </div>

      <div className="cache-info">💾 Data is cached for 10 minutes to improve performance and reduce API calls</div>
    </div>
  );
}
