package main

import (
	"errors"
	"net/mail"
	"strings"
)

const (
	maxEmailLength = 254
	maxChirpLength = 140
)

func validateEmail(email string) error {
	if len(email) == 0 || len(email) > maxEmailLength || strings.ContainsAny(email, "\r\n") {
		return errors.New("invalid email")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return errors.New("invalid email")
	}
	return nil
}

func validatePassword(password string) error {
	if strings.TrimSpace(password) == "" {
		return errors.New("invalid password")
	}
	return nil
}
