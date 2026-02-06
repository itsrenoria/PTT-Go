package ptt

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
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
		return nil
	}

	// Single number returns as array
	if len(numbers) == 1 {
		return numbers
	}

	return nil
}

// TransformRangeXOfY parses patterns like "16 of 26" and returns 1..16
func TransformRangeXOfY(value string, result *TorrentInfo, field string) interface{} {
	re := regexp.MustCompile(`\d+`)
	matches := re.FindAllString(value, -1)
	if len(matches) != 1 {
		return nil
	}
	n, err := strconv.Atoi(matches[0])
	if err != nil || n <= 0 {
		return nil
	}
	out := make([]int, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, i)
	}
	return out
}

var monthMapping = map[*regexp.Regexp]string{
	regexp.MustCompile(`(?i)\bJanu\b`): "Jan",
	regexp.MustCompile(`(?i)\bFebr\b`): "Feb",
	regexp.MustCompile(`(?i)\bMarc\b`): "Mar",
	regexp.MustCompile(`(?i)\bApri\b`): "Apr",
	regexp.MustCompile(`(?i)\bMay\b`):  "May",
	regexp.MustCompile(`(?i)\bJune\b`): "Jun",
	regexp.MustCompile(`(?i)\bJuly\b`): "Jul",
	regexp.MustCompile(`(?i)\bAugu\b`): "Aug",
	regexp.MustCompile(`(?i)\bSept\b`): "Sep",
	regexp.MustCompile(`(?i)\bOcto\b`): "Oct",
	regexp.MustCompile(`(?i)\bNove\b`): "Nov",
	regexp.MustCompile(`(?i)\bDece\b`): "Dec",
}

func sanitizeDate(value string) string {
	s := regexp.MustCompile(`\W+`).ReplaceAllString(value, " ")
	s = strings.TrimSpace(s)
	for re, repl := range monthMapping {
		s = re.ReplaceAllString(s, repl)
	}
	// Drop ordinal suffixes (1st, 2nd, 3rd, 4th...)
	s = regexp.MustCompile(`(?i)\b(\d{1,2})(st|nd|rd|th)\b`).ReplaceAllString(s, "$1")
	return s
}

// TransformDate parses a date using Go time layouts and returns YYYY-MM-DD
func TransformDate(layouts ...string) Transformer {
	return func(value string, result *TorrentInfo, field string) interface{} {
		sanitized := sanitizeDate(value)
		for _, layout := range layouts {
			if t, err := time.Parse(layout, sanitized); err == nil {
				return t.Format("2006-01-02")
			}
		}
		return nil
	}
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
const nonEnglishChars = "\u3040-\u30ff\u3400-\u4dbf\u4e00-\u9fff\uf900-\ufaff\uff66-\uff9f\u0400-\u04ff\u0600-\u06ff\u0750-\u077f\u0c80-\u0cff\u0d00-\u0d7f\u0e00-\u0e7f"

var (
	movieRegex                 = regexp.MustCompile(`(?i)[\[(]movie[)\]]`)
	notAllowedSymbolsStartEnd  = regexp.MustCompile(`^[^\w` + nonEnglishChars + `#\[【★]+|[ \-:/\\[|{(#$&^]+$`)
	remainingNotAllowedSymbols = regexp.MustCompile(`^[^\w` + nonEnglishChars + `#]+|\]$`)
	redundantSymbolsAtEnd      = regexp.MustCompile(`[ \-:./\\]+$`)
	emptyBracketsRegex         = regexp.MustCompile(`\(\s*\)|\[\s*\]|\{\s*\}`)
	parenthesesWithoutContent  = regexp.MustCompile(`\(\W*\)|\[\W*\]|\{\W*\}`)
	mp3Regex                   = regexp.MustCompile(`(?i)\bmp3$`)
	spacingRegex               = regexp.MustCompile(`\s+`)
	specialCharSpacing         = regexp.MustCompile(`[\-\+\_\{\}\[\]]\W{2,}`)
	starRegex1                 = regexp.MustCompile(`^[[\[【★].*[\]】★][ .]?(.+)`)
	starRegex2                 = regexp.MustCompile(`(.+)[ .]?[[\[【★].*[\]】★]$`)
	russianCastRegex           = regexp.MustCompile(`\([^)]*[\x{0400}-\x{04FF}][^)]*\)$`)
	altTitlesRegex             = regexp.MustCompile(`[^/|(]*[` + nonEnglishChars + `][^/|]*[/|]|[/|][^/|(]*[` + nonEnglishChars + `][^/|]*`)
)

type nonEnglishSpan struct {
	pos int
	end int
}

func isNonEnglishRune(r rune) bool {
	switch {
	case r >= 0x3040 && r <= 0x30ff:
		return true
	case r >= 0x3400 && r <= 0x4dbf:
		return true
	case r >= 0x4e00 && r <= 0x9fff:
		return true
	case r >= 0xf900 && r <= 0xfaff:
		return true
	case r >= 0xff66 && r <= 0xff9f:
		return true
	case r >= 0x0400 && r <= 0x04ff:
		return true
	case r >= 0x0600 && r <= 0x06ff:
		return true
	case r >= 0x0750 && r <= 0x077f:
		return true
	case r >= 0x0c80 && r <= 0x0cff:
		return true
	case r >= 0x0d00 && r <= 0x0d7f:
		return true
	case r >= 0x0e00 && r <= 0x0e7f:
		return true
	default:
		return false
	}
}

func hasAsciiLetter(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			return true
		}
	}
	return false
}

func hasAsciiLetterNotLast(s string) bool {
	if len(s) < 2 {
		return false
	}
	for i := 0; i < len(s)-1; i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			return true
		}
	}
	return false
}

func hasAsciiLetterNotFirst(s string) bool {
	if len(s) < 2 {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			return true
		}
	}
	return false
}

func collectNonEnglishSpans(s string) []nonEnglishSpan {
	spans := []nonEnglishSpan{}
	for idx, r := range s {
		if !isNonEnglishRune(r) {
			continue
		}
		size := utf8.RuneLen(r)
		if size < 1 {
			size = 1
		}
		spans = append(spans, nonEnglishSpan{pos: idx, end: idx + size})
	}
	return spans
}

func findNotOnlyNonEnglishSpan(s string) (int, int, bool) {
	nonEnglish := collectNonEnglishSpans(s)
	if len(nonEnglish) < 2 {
		return 0, 0, false
	}

	// Pattern 1: ASCII before a non-English run, with no non-English in between.
	has1 := false
	start1, end1 := 0, 0
	for i := 0; i < len(nonEnglish)-1; i++ {
		prevEnd := 0
		if i > 0 {
			prevEnd = nonEnglish[i-1].end
		}
		gap := s[prevEnd:nonEnglish[i].pos]
		if hasAsciiLetterNotLast(gap) {
			has1 = true
			start1 = nonEnglish[i].pos
			end1 = nonEnglish[len(nonEnglish)-1].end
			break
		}
	}

	// Pattern 2: ASCII after a non-English run, before any next non-English.
	has2 := false
	start2, end2 := 0, 0
	start2 = nonEnglish[0].pos
	for j := len(nonEnglish) - 1; j >= 1; j-- {
		nextPos := len(s)
		if j+1 < len(nonEnglish) {
			nextPos = nonEnglish[j+1].pos
		}
		segment := s[nonEnglish[j].end:nextPos]
		if hasAsciiLetterNotFirst(segment) {
			has2 = true
			end2 = nonEnglish[j].end
			break
		}
	}

	if has1 && (!has2 || start1 <= start2) {
		return start1, end1, true
	}
	if has2 {
		return start2, end2, true
	}
	return 0, 0, false
}

func stripNotOnlyNonEnglish(s string) string {
	trimmed := s
	for {
		start, end, ok := findNotOnlyNonEnglishSpan(trimmed)
		if !ok {
			break
		}
		trimmed = trimmed[:start] + trimmed[end:]
	}
	return trimmed
}

// cleanTitle cleans up a title by removing unwanted characters.
func cleanTitle(title string) string {
	cleaned := strings.ReplaceAll(title, "_", " ")
	cleaned = movieRegex.ReplaceAllString(cleaned, "")
	cleaned = notAllowedSymbolsStartEnd.ReplaceAllString(cleaned, "")
	cleaned = russianCastRegex.ReplaceAllString(cleaned, "")
	if strings.Contains(cleaned, "/") {
		trimmed := strings.TrimSpace(cleaned)
		if strings.HasSuffix(trimmed, ")") {
			slash := strings.Index(trimmed, "/")
			if slash != -1 {
				if openRel := strings.Index(trimmed[slash:], "("); openRel != -1 {
					cleaned = strings.TrimSpace(trimmed[:slash+openRel])
				}
			}
		}
	}
	cleaned = starRegex1.ReplaceAllString(cleaned, "$1")
	cleaned = starRegex2.ReplaceAllString(cleaned, "$1")
	cleaned = altTitlesRegex.ReplaceAllString(cleaned, "")
	cleaned = stripNotOnlyNonEnglish(cleaned)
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
