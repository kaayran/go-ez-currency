package rates_test

import (
	"math"
	"testing"

	"github.com/kaayran/go-ez-currency/internal/rates"
)

func TestConvert(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		amount float64
		rate   float64
		want   float64
	}{
		{name: "whole", amount: 100, rate: 0.86186, want: 86.186},
		{name: "zero amount", amount: 0, rate: 1.5, want: 0},
		{name: "identity rate", amount: 42, rate: 1, want: 42},
		{name: "fractional", amount: 2.5, rate: 4, want: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := rates.Convert(tt.amount, tt.rate)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Convert(%v, %v) = %v, want %v", tt.amount, tt.rate, got, tt.want)
			}
		})
	}
}
