package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name string
		dob  string
		now  string
		want int
	}{
		{"birthday passed", "1990-01-10", "2025-12-15", 35},
		{"birthday today", "2000-12-15", "2025-12-15", 25},
		{"birthday upcoming", "2000-12-20", "2025-12-15", 24},
		{"future dob", "2030-01-01", "2025-01-01", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dob, _ := time.Parse("2006-01-02", tt.dob)
			now, _ := time.Parse("2006-01-02", tt.now)
			got := CalculateAge(dob, now)
			if got != tt.want {
				t.Fatalf("CalculateAge() = %d, want %d", got, tt.want)
			}
		})
	}
}





