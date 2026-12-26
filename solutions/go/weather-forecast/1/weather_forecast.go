// Package weather provides methods to acquire weather forecast data.
package weather

var (
	// CurrentCondition indicates the current condition of the forecasted location.
	CurrentCondition string
	// CurrentLocation indicates the current locatin of the forecast.
	CurrentLocation  string
)

// Forecast predicts the current condition of the provided city.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
