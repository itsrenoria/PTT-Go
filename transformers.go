package ptt

import (
	"regexp"
	"strconv"
	"strings"
)

// Transformer is a function that transforms a matched value.
type Transformer func(value string, result *TorrentInfo, field string) interface{}

// TransformNone returns the value unchanged.
func TransformNone(value string, result *TorrentInfo, field string) interface{} {
	return strings.TrimSpace(value)
}

// TransformValue returns a transformer that replaces the match with a fixed value.
func TransformValue(val string) Transformer {
	return func(value string, result *TorrentInfo, field string) interface{} {
		// Support $1 substitution
		if strings.Contains(val, "$1") {
			return strings.ReplaceAll(val, "$1", value)
		}
		return val
	}
}

// TransformInteger converts the matched value to an integer.
func TransformInteger(value string, result *TorrentInfo, field string) interface{} {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return nil
	}
	return n
}

// TransformFirstInteger extracts the first integer from the value.
func TransformFirstInteger(value string, result *TorrentInfo, field string) interface{} {
	re := regexp.MustCompile(`\d+`)
	match := re.FindString(value)
	if match == "" {
		return nil
	}
	n, err := strconv.Atoi(match)
	if err != nil {
		return nil
	}
	return n
}

// TransformBoolean always returns true (used for flag fields).
func TransformBoolean(value string, result *TorrentInfo, field string) interface{} {
	return true
}

// TransformLowercase converts the value to lowercase.
func TransformLowercase(value string, result *TorrentInfo, field string) interface{} {
	return strings.ToLower(strings.TrimSpace(value))
}

// TransformUppercase converts the value to uppercase.
func TransformUppercase(value string, result *TorrentInfo, field string) interface{} {
	return strings.ToUpper(strings.TrimSpace(value))
}

// TransformResolution normalizes resolution strings.
func TransformResolution(value string, result *TorrentInfo, field string) interface{} {
	v := strings.ToLower(strings.TrimSpace(value))
	switch {
	case strings.Contains(v, "2160") || strings.Contains(v, "4k"):
		return "2160p"
	case strings.Contains(v, "1440") || strings.Contains(v, "2k"):
		return "1440p"
	case strings.Contains(v, "1080"):
		return "1080p"
	case strings.Contains(v, "720"):
		return "720p"
	case strings.Contains(v, "480"):
		return "480p"
	case strings.Contains(v, "360"):
		return "360p"
	case strings.Contains(v, "240"):
		return "240p"
	}
	return v
}

// TransformRange parses a range of numbers (e.g., "1-5" -> [1,2,3,4,5]).
func TransformRange(value string, result *TorrentInfo, field string) interface{} {
	re := regexp.MustCompile(`\d+`)
	matches := re.FindAllString(value, -1)
	if len(matches) == 0 {
		return nil
	}

	numbers := make([]int, 0, len(matches))
	for _, m := range matches {
		n, err := strconv.Atoi(m)
		if err == nil {
			numbers = append(numbers, n)
		}
	}

	if len(numbers) == 0 {
		return nil
	}

	// If two numbers with second > first, it's a range
	if len(numbers) == 2 && numbers[0] < numbers[1] {
		result := make([]int, 0, numbers[1]-numbers[0]+1)
		for i := numbers[0]; i <= numbers[1]; i++ {
			result = append(result, i)
		}
		return result
	}

	// If more than 2 numbers and they're consecutive, return as-is
	if len(numbers) > 2 {
		consecutive := true
		for i := 0; i < len(numbers)-1; i++ {
			if numbers[i+1] != numbers[i]+1 {
				consecutive = false
				break
			}
		}
		if consecutive {
			return numbers
		}
	}

	// Single number or non-consecutive, return as array
	if len(numbers) == 1 {
		return numbers
	}

	return numbers
}

// TransformArray wraps a transformer to return an array with a single value.
func TransformArray(chain Transformer) Transformer {
	return func(value string, result *TorrentInfo, field string) interface{} {
		if chain == nil {
			return []string{value}
		}
		v := chain(value, result, field)
		if v == nil {
			return nil
		}
		switch val := v.(type) {
		case int:
			return []int{val}
		case string:
			return []string{val}
		default:
			return v
		}
	}
}

// TransformUniqConcat returns a transformer that appends unique values to a slice.
func TransformUniqConcat(chain Transformer) Transformer {
	return func(value string, result *TorrentInfo, field string) interface{} {
		var newVal interface{}
		if chain != nil {
			newVal = chain(value, result, field)
		} else {
			newVal = value
		}
		if newVal == nil {
			return nil
		}

		// Get existing values based on field type
		switch field {
		case "audio":
			return appendUniqString(result.Audio, newVal)
		case "channels":
			return appendUniqString(result.Channels, newVal)
		case "hdr":
			return appendUniqString(result.HDR, newVal)
		case "languages":
			return appendUniqString(result.Languages, newVal)
		case "extras":
			return appendUniqString(result.Extras, newVal)
		}

		// Default: create new slice
		if s, ok := newVal.(string); ok {
			return []string{s}
		}
		return nil
	}
}

// appendUniqString appends a value to a slice if it doesn't already exist.
func appendUniqString(existing []string, newVal interface{}) []string {
	s, ok := newVal.(string)
	if !ok {
		return existing
	}
	for _, v := range existing {
		if v == s {
			return existing
		}
	}
	return append(existing, s)
}

// Title cleaning regexes
var (
	movieRegex                     = regexp.MustCompile(`(?i)\[(movie)\]`)
	notAllowedSymbolsStartEnd      = regexp.MustCompile(`^[^\w\p{Han}\p{Hiragana}\p{Katakana}\p{Cyrillic}#\[【★]+|[ \-:/\\[|{(#$&^]+$`)
	remainingNotAllowedSymbols     = regexp.MustCompile(`^[^\w\p{Han}\p{Hiragana}\p{Katakana}\p{Cyrillic}#]+|\]$`)
	redundantSymbolsAtEnd          = regexp.MustCompile(`[ \-:./\\]+$`)
	emptyBracketsRegex             = regexp.MustCompile(`\(\s*\)|\[\s*\]|\{\s*\}`)
	parenthesesWithoutContent      = regexp.MustCompile(`\(\W*\)|\[\W*\]|\{\W*\}`)
	mp3Regex                       = regexp.MustCompile(`(?i)\bmp3$`)
	spacingRegex                   = regexp.MustCompile(`\s+`)
	specialCharSpacing             = regexp.MustCompile(`[\-\+\_\{\}\[\]]\W{2,}`)
	starRegex1                     = regexp.MustCompile(`^[[\[【★].*[\]】★][ .]?(.+)`)
	starRegex2                     = regexp.MustCompile(`(.+)[ .]?[[\[【★].*[\]】★]$`)
	// Note: Original Python used lookbehind which Go doesn't support
	// Simplified to just match Russian text in parentheses at end
	russianCastRegex               = regexp.MustCompile(`\([^)]*[\x{0400}-\x{04FF}][^)]*\)$`)
	altTitlesRegex                 = regexp.MustCompile(`[^/|(]*[\x{3040}-\x{30FF}\x{3400}-\x{4DBF}\x{4E00}-\x{9FFF}\x{0400}-\x{04FF}][^/|]*[/|]|[/|][^/|(]*[\x{3040}-\x{30FF}\x{3400}-\x{4DBF}\x{4E00}-\x{9FFF}\x{0400}-\x{04FF}][^/|]*`)
)

// cleanTitle cleans up a title by removing unwanted characters.
func cleanTitle(title string) string {
	cleaned := strings.ReplaceAll(title, "_", " ")
	cleaned = movieRegex.ReplaceAllString(cleaned, "")
	cleaned = notAllowedSymbolsStartEnd.ReplaceAllString(cleaned, "")
	cleaned = starRegex1.ReplaceAllString(cleaned, "$1")
	cleaned = starRegex2.ReplaceAllString(cleaned, "$1")
	cleaned = remainingNotAllowedSymbols.ReplaceAllString(cleaned, "")
	cleaned = emptyBracketsRegex.ReplaceAllString(cleaned, "")
	cleaned = mp3Regex.ReplaceAllString(cleaned, "")
	cleaned = parenthesesWithoutContent.ReplaceAllString(cleaned, "")
	cleaned = specialCharSpacing.ReplaceAllString(cleaned, "")

	// Remove unbalanced brackets
	brackets := []struct{ open, close string }{
		{"{", "}"},
		{"[", "]"},
		{"(", ")"},
	}
	for _, b := range brackets {
		if strings.Count(cleaned, b.open) != strings.Count(cleaned, b.close) {
			cleaned = strings.ReplaceAll(cleaned, b.open, "")
			cleaned = strings.ReplaceAll(cleaned, b.close, "")
		}
	}

	// Replace dots with spaces if no spaces present
	if !strings.Contains(cleaned, " ") && strings.Contains(cleaned, ".") {
		cleaned = strings.ReplaceAll(cleaned, ".", " ")
	}

	cleaned = redundantSymbolsAtEnd.ReplaceAllString(cleaned, "")
	cleaned = spacingRegex.ReplaceAllString(cleaned, " ")
	return strings.TrimSpace(cleaned)
}

// Language translation map
var languageTranslation = map[string]string{
	"en": "English", "ja": "Japanese", "zh": "Chinese", "ru": "Russian",
	"ar": "Arabic", "pt": "Portuguese", "es": "Spanish", "fr": "French",
	"de": "German", "it": "Italian", "ko": "Korean", "hi": "Hindi",
	"bn": "Bengali", "pa": "Punjabi", "mr": "Marathi", "gu": "Gujarati",
	"ta": "Tamil", "te": "Telugu", "kn": "Kannada", "ml": "Malayalam",
	"th": "Thai", "vi": "Vietnamese", "id": "Indonesian", "tr": "Turkish",
	"he": "Hebrew", "fa": "Persian", "uk": "Ukrainian", "el": "Greek",
	"lt": "Lithuanian", "lv": "Latvian", "et": "Estonian", "pl": "Polish",
	"cs": "Czech", "sk": "Slovak", "hu": "Hungarian", "ro": "Romanian",
	"bg": "Bulgarian", "sr": "Serbian", "hr": "Croatian", "sl": "Slovenian",
	"nl": "Dutch", "da": "Danish", "fi": "Finnish", "sv": "Swedish",
	"no": "Norwegian", "ms": "Malay", "la": "Latino",
}

// translateLanguages converts language codes to full names.
func translateLanguages(codes []string) []string {
	result := make([]string, 0, len(codes))
	for _, code := range codes {
		if name, ok := languageTranslation[code]; ok {
			result = append(result, name)
		}
	}
	return result
}
