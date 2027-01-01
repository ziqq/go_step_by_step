//go:build practice

package main

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestPracticeEffectiveTimeouts(t *testing.T) {
	const ms = time.Millisecond
	const max = math.MaxInt32 * ms
	for _, tt := range []struct {
		name  string
		input timeoutPlan
		want  timeoutPlan
	}{
		{"all disabled", timeoutPlan{}, timeoutPlan{}},
		{"transaction disabled", timeoutPlan{0, 80 * ms, 150 * ms}, timeoutPlan{0, 80 * ms, 150 * ms}},
		{"both shorter", timeoutPlan{300 * ms, 80 * ms, 150 * ms}, timeoutPlan{300 * ms, 80 * ms, 150 * ms}},
		{"statement shorter", timeoutPlan{100 * ms, 80 * ms, 150 * ms}, timeoutPlan{100 * ms, 80 * ms, 0}},
		{"idle shorter", timeoutPlan{100 * ms, 150 * ms, 80 * ms}, timeoutPlan{100 * ms, 0, 80 * ms}},
		{"exact ties", timeoutPlan{100 * ms, 100 * ms, 100 * ms}, timeoutPlan{100 * ms, 0, 0}},
		{"disabled statement", timeoutPlan{max, 0, ms}, timeoutPlan{max, 0, ms}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := effectiveTimeouts(tt.input)
			if err != nil || got != tt.want {
				t.Errorf("effectiveTimeouts(%+v) = (%+v, %v), want (%+v, nil)", tt.input, got, err, tt.want)
			}
		})
	}
}

func TestPracticeRejectsInvalidTimeoutsBeforeDisablingRedundantValues(t *testing.T) {
	const ms = time.Millisecond
	for _, input := range []timeoutPlan{
		{transaction: -ms},
		{statement: -ms},
		{idle: -ms},
		{transaction: ms + time.Nanosecond},
		{transaction: ms, statement: ms + time.Nanosecond},
		{transaction: ms, idle: (math.MaxInt32 + 1) * ms},
	} {
		got, err := effectiveTimeouts(input)
		if got != (timeoutPlan{}) || !errors.Is(err, errInvalidBudget) {
			t.Errorf("effectiveTimeouts(%+v) = (%+v, %v), want empty plan and errInvalidBudget", input, got, err)
		}
	}
}
