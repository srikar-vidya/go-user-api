package models

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {

	dob := time.Date(
		2003,
		time.May,
		10,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	age := CalculateAge(dob)

	if age <= 0 {
		t.Errorf("expected positive age, got %d", age)
	}
}