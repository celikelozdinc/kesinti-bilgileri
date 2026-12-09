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
func Same(a, b string) bool {
	left := Key(a)
	right := Key(b)
	if left == "" || right == "" {
		slog.Info("street comparison has an empty key", "a", a, "b", b, "left", left, "right", right)
		return false
	}
	slog.Info("street comparison keys are present", "a", a, "b", b, "left", left, "right", right)
	if left == right {
		slog.Info("streets match", "a", a, "b", b, "key", left)
		return true
	}
	slog.Info("streets differ", "a", a, "b", b, "left", left, "right", right)
	return false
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
