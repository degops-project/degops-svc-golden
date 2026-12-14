package types

import (
	"errors"
	"regexp"
)

var ErrInvalidName = errors.New("invalid name. Must be a valid string as slug-formatted")

var validNamePattern = regexp.MustCompile(`^[A-Za-z](?:[A-Za-z0-9-]*[A-Za-z0-9])?$`)

type Name struct {
	value string
}

func NewName(value string) (Name, error) {
	if !validNamePattern.MatchString(value) {
		return Name{}, ErrInvalidName
	}

	return Name{value: value}, nil
}
