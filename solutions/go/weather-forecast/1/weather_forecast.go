// Package weather -> Pacote que contém ferramentas de meteorologia no geral.
package weather



var (
	// CurrentCondition é a condição do tempo na localização atual.
	CurrentCondition string
	// CurrentLocation é a atual localização.
	CurrentLocation  string
)

// Forecast retorna a condição do clima.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
