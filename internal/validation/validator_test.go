package validation

import (
	"testing"
)

func TestInit(t *testing.T) {
	Init()
	if Validator == nil {
		t.Fatal("Validator must not be nil after Init()")
	}
}

type usernameStruct struct {
	Username string `validate:"username"`
}

func validateUsername(username string) bool {
	Init()
	s := usernameStruct{Username: username}
	return Validator.Struct(s) == nil
}

func TestUsernameValid(t *testing.T) {
	cases := []string{
		"alice",
		"Bob",
		"user_name",
		"abc123",
		"_private",
		"A1b2C3",
		"username123",
	}
	for _, tc := range cases {
		if !validateUsername(tc) {
			t.Errorf("expected %q to be valid username", tc)
		}
	}
}

func TestUsernameStartsWithDigitInvalid(t *testing.T) {
	cases := []string{
		"1user",
		"9abc",
		"0_test",
	}
	for _, tc := range cases {
		if validateUsername(tc) {
			t.Errorf("expected %q starting with digit to be invalid", tc)
		}
	}
}

func TestUsernameEmptyInvalid(t *testing.T) {
	if validateUsername("") {
		t.Error("empty username should be invalid")
	}
}

func TestUsernameSpecialCharsInvalid(t *testing.T) {
	cases := []string{
		"user name",  // space
		"user-name",  // hyphen
		"user@name",  // at sign
		"user.name",  // dot
		"user!",      // exclamation
		"пользователь", // cyrillic
	}
	for _, tc := range cases {
		if validateUsername(tc) {
			t.Errorf("expected %q with special chars to be invalid", tc)
		}
	}
}

func TestUsernameOnlyUnderscoreValid(t *testing.T) {
	if !validateUsername("_") {
		t.Error("single underscore should be a valid username")
	}
}

func TestUsernameOnlyDigitsInvalid(t *testing.T) {
	// starts with digit
	if validateUsername("123456") {
		t.Error("all-digit username should be invalid (starts with digit)")
	}
}

func TestUsernameOnlyLettersValid(t *testing.T) {
	if !validateUsername("abcdefg") {
		t.Error("all-letters username should be valid")
	}
}
