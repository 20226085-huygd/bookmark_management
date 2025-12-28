package service

import (
	"bytes"
	"crypto/rand"
	"math/big"
)

const (
	charset    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	passLength = 10
)

type passwordService struct {
}

//go:generate mockery --name Password --filename password_service.go
type Password interface {
	GeneratePassword() (string, error)
}

// NewPasswordService creates a new password service.
func NewPasswordService() Password {
	return &passwordService{}
}

// GeneratePassword generates a random password of a specified length.
func (p *passwordService) GeneratePassword() (string, error) {
	var strBuilder bytes.Buffer

	for i := 0; i < passLength; i++ {
		randomIndex, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}

		strBuilder.WriteByte(charset[randomIndex.Int64()])
	}

	return strBuilder.String(), nil
}
