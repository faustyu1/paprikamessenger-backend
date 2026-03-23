package validation

import (
	"regexp"
	"unicode"

	"github.com/go-playground/validator/v10"
)

var Validator *validator.Validate

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func Init() {
	Validator = validator.New()
	Validator.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		s := fl.Field().String()
		if len(s) == 0 {
			return false
		}
		if unicode.IsDigit(rune(s[0])) {
			return false
		}
		return usernameRe.MatchString(s)
	})
}
