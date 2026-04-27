package player

import "strings"

func ValidateName(name string) error {
	name = strings.TrimSpace(name)

	if len(name) < 3 || len(name) > 20 {
		return ErrInvalidPlayerName
	}

	return nil
}
