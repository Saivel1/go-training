package main

import (
	"errors"
	"fmt"
	"regexp"
	"testing"
)

func TestMaskEmail(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		want    string
		wantErr error
	}{
		{name: "valid email", email: "example@mail.com", want: "e******@mail.com", wantErr: nil},
		{name: "no email", email: "", want: "", wantErr: ErrEmptyEmail},
		{name: "invalid email postfix", email: "example@", want: "", wantErr: ErrInvalidEmail},
		{name: "invalid email prefix", email: "@mail.com", want: "", wantErr: ErrInvalidEmail},
		{name: "invalid email prefix with 1 letter", email: "a@mail.com", want: "", wantErr: ErrInvalidEmail},
		{name: "invalid email with two @", email: "a@b@mail.com", want: "", wantErr: ErrInvalidEmail},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MaskEmail(tc.email)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("MaskEmail(%q) error = %v, wantErr %v", tc.email, err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("MaskEmail(%q) = %s, want %s", tc.email, got, tc.want)
			}
		})
	}
}

type fakeUserRepo struct {
	users map[int]string
}

func (s *fakeUserRepo) GetEmail(id int) (string, error) {
	val, ok := s.users[id]

	if !ok {
		return "", fmt.Errorf("user not found by key: %d, %w", id, ErrUserNotFound)
	}

	return val, nil
}

func TestGetMaskedEmail(t *testing.T) {
	tests := []struct {
		name    string
		id      int
		want    string
		wantErr error
	}{
		{name: "valid email", id: 1, want: "e******@mail.com", wantErr: nil},
		{name: "no email", id: 20, want: "", wantErr: ErrUserNotFound},
		{name: "invalid email postfix", id: 3, want: "", wantErr: ErrInvalidEmail},
	}

	repo := fakeUserRepo{users: map[int]string{
		1: "example@mail.com",
		3: "e@@@@@@@@@@@",
	}}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GetMaskedUserEmail(&repo, tc.id)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("GetMaskedUserEmail(%d) error = %v, wantErr %v", tc.id, err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("GetMaskedUserEmail(%d) = %s, want %s", tc.id, got, tc.want)
			}
		})
	}
}

var reStar = regexp.MustCompile(`(^[a-zA-Z0-9._-]\*+)@(\w+\.\w+)`)

func FuzzMaskEmail(f *testing.F) {

	f.Add("example@mail.com")
	f.Add("")
	f.Add("some@m@masa.com")

	f.Fuzz(func(t *testing.T, email string) {
		st, err := MaskEmail(email)

		if err != nil {
			return
		}

		if !reStar.MatchString(st) {
			t.Errorf("MaskEmail(%q) = %s", email, st)
		}

	})
}

func BenchmarkMaskEmail(b *testing.B) {
	for b.Loop() {
		_, _ = MaskEmail("example@mail.com")
	}
}


func TestDomainsCounter(t *testing.T) {
	tests := []struct {
		name    string
		vars    []string
		want    map[string]int
		wantErr error
	}{
		{
		name: "valid email", 
		vars: []string{"example@mail.com", "example@mail.ru", "example@mail.su"}, 
		want: map[string]int{"mail.com": 1, "mail.ru": 1, "mail.su": 1}, 
		wantErr: nil,
		},
		{
		name: "valid email 2 email.com", 
		vars: []string{"example@mail.com", "example@mail.com", "example@mail.ru", "example@mail.su"}, 
		want: map[string]int{"mail.com": 2, "mail.ru": 1, "mail.su": 1}, 
		wantErr: nil,
		},
		{
		name: "invalid email", 
		vars: []string{"examp@le@mail.com", "example@mail.com", "example@mail.ru", "example@mail.su"}, 
		want: map[string]int{"mail.com": 1, "mail.ru": 1, "mail.su": 1}, 
		wantErr: nil,
		},
	}
	
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CountDomainsConcurrent(tc.vars)
			

			for dom, cnt := range tc.want {
				if got[dom] != cnt {
					t.Errorf("Got: %d != Want: %d\n", got[dom], cnt)
				}
			}
		})
	}

}
