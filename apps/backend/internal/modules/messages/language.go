package messages

import (
	"strconv"
	"strings"
)

type Language string

const (
	Uzbek   Language = "uz"
	Russian Language = "ru"
	English Language = "en"
)

// ParseLanguage picks the preferred supported language of an Accept-Language header, Uzbek by default.
func ParseLanguage(acceptLanguage string) Language {
	best, bestQuality := Uzbek, 0.0
	for entry := range strings.SplitSeq(acceptLanguage, ",") {
		tag, parameters, _ := strings.Cut(entry, ";")
		primary, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		language := Language(primary)
		if language != Uzbek && language != Russian && language != English {
			continue
		}
		quality := 1.0
		if value, ok := strings.CutPrefix(strings.TrimSpace(parameters), "q="); ok {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				continue
			}
			quality = parsed
		}
		if quality > bestQuality {
			best, bestQuality = language, quality
		}
	}
	return best
}
