package street

import (
	"log/slog"
	"strings"
	"unicode"
)

// Longer suffixes come first so "sk." is removed before "sk".
var suffixes = []string{" sokak", " cadde", " sk.", " cd.", " sk", " cd"}

// Key folds a street name and drops a trailing type suffix.
func Key(name string) string {
	folded := fold(name)
	slog.Info("street folded", "in", name, "folded", folded)
	if folded == "" {
		slog.Info("street key is empty", "in", name)
		return ""
	}
	slog.Info("street folded name is present", "in", name, "folded", folded)

	for _, suffix := range suffixes {
		if strings.HasSuffix(folded, suffix) {
			key := strings.Trim(strings.TrimSuffix(folded, suffix), " .")
			slog.Info("street suffix stripped", "in", name, "suffix", strings.TrimSpace(suffix), "key", key)
			return key
		}
		slog.Info("street suffix does not match", "in", name, "suffix", strings.TrimSpace(suffix))
	}
	slog.Info("street has no suffix", "in", name, "key", folded)
	return folded
}

// Same reports whether two street names are the same street.
// first is the name from config. second is the name from the response.
func Same(first, second string) bool {
	firstKey := Key(first)
	secondKey := Key(second)
	if firstKey == "" || secondKey == "" {
		slog.Info("street comparison has an empty key", "firstFromConfig", first, "secondFromApiResponse", second, "firstKeyFromConfig", firstKey, "secondKeyFromApiResponse", secondKey)
		return false
	}
	slog.Info("street comparison keys are present", "firstFromConfig", first, "secondFromApiResponse", second, "firstKeyFromConfig", firstKey, "secondKeyFromApiResponse", secondKey)
	if firstKey == secondKey {
		slog.Info("streets match", "firstFromConfig", first, "secondFromApiResponse", second, "firstKeyFromConfig", firstKey, "secondKeyFromApiResponse", secondKey)
		return true
	}
	slog.Info("streets differ", "firstFromConfig", first, "secondFromApiResponse", second, "firstKeyFromConfig", firstKey, "secondKeyFromApiResponse", secondKey)
	return false
}

// Match returns the first part of a comma-separated cell that is one of wanted.
func Match(cell string, wanted []string) (string, bool) {
	for _, part := range strings.Split(cell, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			slog.Info("street part is blank")
			continue
		}
		slog.Info("street part is present", "part", part)
		for _, name := range wanted {
			if Same(name, part) {
				slog.Info("configured street matched", "wanted", name, "part", part)
				return part, true
			}
			slog.Info("configured street missed", "wanted", name, "part", part)
		}
	}
	slog.Info("row has no configured street")
	return "", false
}

func fold(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		switch r {
		case 'İ', 'I', 'ı', 'i':
			b.WriteByte('i')
		case 'Ş', 'ş':
			b.WriteByte('s')
		case 'Ğ', 'ğ':
			b.WriteByte('g')
		case 'Ü', 'ü':
			b.WriteByte('u')
		case 'Ö', 'ö':
			b.WriteByte('o')
		case 'Ç', 'ç':
			b.WriteByte('c')
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}
