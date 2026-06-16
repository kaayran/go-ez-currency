package rates

// Convert applies rate to amount. Rounding for display is left to the output
// layer so this stays a pure, easily tested function.
func Convert(amount, rate float64) float64 {
	return amount * rate
}
