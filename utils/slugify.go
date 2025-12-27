package utils

import (
	"regexp"
	"strings"
)

func Slugify(text string) string {
	text = strings.ToLower(text)
	text = strings.TrimSpace(text)

	// hapus karakter non huruf/angka
	reg := regexp.MustCompile(`[^a-z0-9\s-]`)
	text = reg.ReplaceAllString(text, "")

	// ganti spasi jadi strip
	regSpace := regexp.MustCompile(`[\s]+`)
	text = regSpace.ReplaceAllString(text, "-")

	return text
}
