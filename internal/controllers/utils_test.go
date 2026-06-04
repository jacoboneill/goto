package controllers

import (
	"regexp"
	"testing"
)

func TestGenerateToken(t *testing.T) {
	const regex = "^[a-zA-Z0-9]{6}$"

	token, err := generateToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	r, err := regexp.Compile(regex)
	if err != nil {
		t.Fatalf("error on compiling regex: %v", err)
	}
	if !r.MatchString(token) {
		t.Errorf("token %q does not match regex pattern %q", token, regex)
	}
}
