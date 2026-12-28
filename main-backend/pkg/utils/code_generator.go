package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// GenerateResetCode generates a random 6-digit code
func GenerateResetCode() (string, error) {
	code, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "", fmt.Errorf("generate reset code: %w", err)
	}

	return fmt.Sprintf("%06d", code.Int64()+100000), nil
}

// GenerateResetCodeSimple generates a random 6-digit code (simpler approach)
func GenerateResetCodeSimple() (string, error) {
	code, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("generate simple reset code: %w", err)
	}

	return fmt.Sprintf("%06d", code.Int64()), nil
}
