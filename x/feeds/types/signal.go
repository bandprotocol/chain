package types

import (
	"math"
	"strings"
)

// ValidateSignalID validates that a signal ID is non-empty, within the max length,
// and contains no null bytes.
func ValidateSignalID(signalID string) error {
	// Check if the signal ID is empty
	if signalID == "" {
		return ErrInvalidSignal.Wrap(
			"signal id cannot be empty",
		)
	}

	// Check if the signal ID length exceeds the maximum allowed characters
	signalIDLength := len(signalID)
	if uint64(signalIDLength) > MaxSignalIDCharacters {
		return ErrSignalIDTooLarge.Wrapf(
			"maximum number of characters is %d but received %d characters",
			MaxSignalIDCharacters, signalIDLength,
		)
	}

	// Check if the signal ID contains null bytes
	if strings.IndexByte(signalID, 0) >= 0 {
		return ErrInvalidSignal.Wrap(
			"signal id cannot contain null byte",
		)
	}

	return nil
}

// NewSignal creates a new signal
func NewSignal(id string, power int64) Signal {
	return Signal{
		ID:    id,
		Power: power,
	}
}

func (s *Signal) Validate() error {
	if err := ValidateSignalID(s.ID); err != nil {
		return err
	}

	// Check if the signal power is positive
	if s.Power <= 0 {
		return ErrInvalidSignal.Wrap(
			"signal power must be positive",
		)
	}

	return nil
}

// SumPower sums power from a list of signals.
// It returns ErrInvalidSignal if the total power would overflow int64.
func SumPower(signals []Signal) (int64, error) {
	var sum int64
	for _, signal := range signals {
		if signal.Power > 0 && sum > math.MaxInt64-signal.Power {
			return 0, ErrInvalidSignal.Wrap("total signal power overflows int64")
		}
		sum += signal.Power
	}
	return sum, nil
}
