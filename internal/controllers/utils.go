package controllers

import (
	"context"
	"crypto/rand"
	"math/big"
)

func generateToken() (string, error) {
	const (
		charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
		length  = 6
	)

	token := make([]byte, length)
	for i := range token {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		token[i] = charset[n.Int64()]
	}
	return string(token), nil
}

func (c *Controller) generateUniqueToken(ctx context.Context) (string, error) {
	for {
		token, err := generateToken()
		if err != nil {
			return "", err
		}
		exists, err := c.store.TokenExists(ctx, token)
		if err != nil {
			return "", err
		}
		if !exists {
			return token, nil
		}
	}
}
