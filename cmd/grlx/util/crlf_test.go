package util

import "testing"

// Terminal input may use CRLF (for example, on Windows). Treat it as one
// line ending without stripping spaces from the user's actual answer.
func TestPromptsCRLF(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		run   func() (bool, error)
	}{
		{"choice", "YeS\r\n", func() (bool, error) {
			value, err := UserChoice("yes", "no")
			return value == "yes", err
		}},
		{"choice extra", "SKIP\r\n", func() (bool, error) {
			value, err := UserChoice("yes", "no", "skip")
			return value == "skip", err
		}},
		{"default choice", "\r\n", func() (bool, error) {
			value, err := UserChoiceWithDefault("yes", "no")
			return value == "yes", err
		}},
		{"default choice explicit", "NO\r\n", func() (bool, error) {
			value, err := UserChoiceWithDefault("yes", "no")
			return value == "no", err
		}},
		{"confirm", "YES\r\n", func() (bool, error) {
			return UserConfirm("yes", "no")
		}},
		{"default confirm", "\r\n", func() (bool, error) {
			return UserConfirmWithDefault(true)
		}},
		{"default confirm explicit", "Y\r\n", func() (bool, error) {
			return UserConfirmWithDefault(false)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			withStdin(t, test.input, func() {
				captureStdout(t, func() {
					matched, err := test.run()
					if err != nil || !matched {
						t.Errorf("CRLF answer: matched=%v, err=%v", matched, err)
					}
				})
			})
		})
	}
}
