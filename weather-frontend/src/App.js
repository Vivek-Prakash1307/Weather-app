import React, { useState } from "react";
import "./App.css";

const App = () => {
  const [city, setCity] = useState("");
  const [weather, setWeather] = useState(null);
  const [error, setError] = useState("");

  const fetchWeather = async () => {
    setError("");
    setWeather(null);
    try {
      const response = await fetch(`http://localhost:8080/weather?city=${city}`);
      if (!response.ok) throw new Error("City not found or API error.");
      const data = await response.json();
      setWeather(data);
    } catch (err) {
      setError(err.message);
    }
  };

  return (
    <div className="container">
      <h1>🌦 Weather Info</h1>
      <div className="input-section">
        <input
          type="text"
          placeholder="Enter city name (e.g., Tokyo)"
          value={city}
          onChange={(e) => setCity(e.target.value)}
        />
        <button onClick={fetchWeather}>Get Weather</button>
      </div>

      {error && <div className="error">{error}</div>}
      {!error && weather && (
        <div className="card">
          <h2>{weather.name}, {weather.country}</h2>
          <p><strong>Local Time:</strong> {weather.local_time}</p>
          <p><strong>Temperature:</strong> {weather.main.temp}°C</p>
          <p><strong>Feels Like:</strong> {weather.main.feels_like}°C</p>
          <p><strong>Humidity:</strong> {weather.main.humidity}%</p>
          <p><strong>Pressure:</strong> {weather.main.pressure} hPa</p>
          <p><strong>Weather:</strong> {weather.weather[0].description}</p>
          <p><strong>Wind:</strong> {weather.wind.speed} m/s ({weather.wind.direction})</p>
          <p><strong>Clouds:</strong> {weather.clouds.all}%</p>
          <p><strong>Visibility:</strong> {weather.visibility} meters</p>
          <p><strong>Sunrise:</strong> {weather.sunrise_time}</p>
          <p><strong>Sunset:</strong> {weather.sunset_time}</p>
          <p><strong>UV Index:</strong> {weather.uv_index}</p>
          <p><strong>Air Quality:</strong> {weather.air_quality}</p>

          {weather.alerts.length > 0 && (
            <div className="alerts">
              <h3>⚠ Alerts:</h3>
              <ul>
                {weather.alerts.map((alert, i) => (
                  <li key={i}>{alert}</li>
                ))}
              </ul>
            </div>
          )}
        </div>
      )}
    </div>
  );
};

export default App;
