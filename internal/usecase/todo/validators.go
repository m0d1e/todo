package todo

import (
	"strings"
)

func isCorrectStatus(done bool) bool {
	return !done
}

func isDescriptionEmpty(description string) bool {
	return strings.TrimSpace(description) == ""
}

func isCorrectId(id int) bool {
	return id > 0
}
