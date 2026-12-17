package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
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

func MaskEmailsConcurrent(emails []string) []string {
	var wg sync.WaitGroup
	res := make([]string, len(emails))

	for idx := range emails {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			buf, err := MaskEmail(emails[i])

			if err != nil {
				fmt.Printf("Error while processing email(%s): %q", emails[i], err)
			}

			res[i] = buf

		}(idx)
	}
	wg.Wait()

	return res
}

type DomainCounter struct {
	mu      sync.Mutex
	domains map[string]int
}

func NewDomainCounter() *DomainCounter {
	return &DomainCounter{
		domains: make(map[string]int),
	}
}

func (d *DomainCounter) Inc(domain string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.domains[domain]++
}

func (d *DomainCounter) Get(domain string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.domains[domain]
}

func CountDomainsConcurrent(emails []string) map[string]int {
	var wg sync.WaitGroup
	counter := NewDomainCounter()

	for idx := range emails {
		wg.Add(1)
		go func(i int) error {
			defer wg.Done()
			buf, err := MaskEmail(emails[i])

			if err != nil {
				return fmt.Errorf("mask email return error: %w", err)
			}

			_, after, found := strings.Cut(buf, "@")
			if !found {
				return fmt.Errorf("error not found @ in %s", buf)
			}
			domain := after
			counter.Inc(domain)
			return  nil
		}(idx)
	}
	wg.Wait()

	return counter.domains
}
