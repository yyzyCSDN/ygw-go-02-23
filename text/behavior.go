package text

import (
	"strings"
)

func Normalize(text string) string { return strings.Join(strings.Split(text, " "), " ") }
