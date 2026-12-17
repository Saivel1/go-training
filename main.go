package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	ErrEmptyEmail   = errors.New("email is empty")
	ErrInvalidEmail = errors.New("invalid email format")
	ErrUserNotFound = errors.New("user not found")
)

var re = regexp.MustCompile(`^([a-zA-Z0-9._-]{2,})@(\w+\.\w+$)`)

type UserRepo interface {
	GetEmail(id int) (string, error)
}

func MaskEmail(email string) (string, error) {
	if email == "" {
		return "", fmt.Errorf("sended variable is empty: %q, :%w", email, ErrEmptyEmail)
	}

	if strings.Count(email, "@") != 1 {
		return "", fmt.Errorf("sended variable invalid: %q, :%w", email, ErrInvalidEmail)
	}

	matched := re.MatchString(email)

	if !matched {
		return "", fmt.Errorf("sended variable invalid: %q, :%w", email, ErrInvalidEmail)
	}

	email = strings.TrimSpace(email)
	bs := []rune(email)

	for idx := range bs {
		if idx == 0 {
			continue
		}

		if bs[idx] == rune('@') {
			break
		}

		bs[idx] = '*'
	}

	return string(bs), nil
}

func GetMaskedUserEmail(repo UserRepo, id int) (string, error) {
	email, err := repo.GetEmail(id)

	if err != nil {
		return "", fmt.Errorf("error while proccessing user: %w", err)
	}

	return MaskEmail(email)
}
