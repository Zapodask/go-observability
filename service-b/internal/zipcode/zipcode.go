package zipcode

import "regexp"

var pattern = regexp.MustCompile(`^[0-9]{8}$`)

func IsValid(value string) bool {
	return pattern.MatchString(value)
}
