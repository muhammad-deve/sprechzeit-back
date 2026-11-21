// Package speech contains text and timing helpers for the voice pipeline.
package speech

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Splitter turns a streamed reply into complete sentences as early as
// possible, so each sentence can be sent to text-to-speech while the model is
// still generating the next one.
type Splitter struct {
	buf strings.Builder
}

// abbreviations (lower case, without the final dot) that do not end a sentence.
var abbreviations = map[string]bool{
	"z.b": true, "zb": true, "d.h": true, "u.a": true, "usw": true, "bzw": true, "ca": true, "dr": true,
	"nr": true, "str": true, "evtl": true, "ggf": true, "inkl": true, "vgl": true, "s": true, "u": true,
	"mr": true, "mrs": true, "ms": true, "prof": true, "st": true, "e.g": true, "i.e": true, "etc": true,
	"vs": true, "approx": true, "frau": false, "hr": true, "fr": true,
}

// Push adds streamed text and returns any sentences that are now complete.
func (s *Splitter) Push(text string) []string {
	s.buf.WriteString(text)
	cur := s.buf.String()
	var out []string
	start := 0
	for i := 0; i < len(cur); {
		r, size := utf8.DecodeRuneInString(cur[i:])
		end := i + size
		if r == '.' || r == '!' || r == '?' || r == '…' || isCJKStop(r) {
			// Absorb runs of terminal punctuation and closing quotes.
			j := end
			for j < len(cur) {
				r2, s2 := utf8.DecodeRuneInString(cur[j:])
				if strings.ContainsRune(".!?…\"'»«“”’)。！？」』）", r2) {
					j += s2
					continue
				}
				break
			}
			if j >= len(cur) {
				break // need the next character to decide
			}
			next, _ := utf8.DecodeRuneInString(cur[j:])
			// Chinese full stops end a sentence without a following space.
			if (unicode.IsSpace(next) || isCJKStop(r)) && !(r == '.' && isNonTerminalDot(cur[start:i])) {
				sentence := strings.TrimSpace(cur[start:j])
				if countLetters(sentence) >= 2 {
					out = append(out, sentence)
					start = j
				}
			}
			i = j
			continue
		}
		i = end
	}
	rest := cur[start:]
	s.buf.Reset()
	s.buf.WriteString(rest)
	return out
}

// isCJKStop reports full-width sentence-ending punctuation (Chinese).
func isCJKStop(r rune) bool { return r == '。' || r == '！' || r == '？' }

// Flush returns whatever text remains at the end of the stream.
func (s *Splitter) Flush() string {
	rest := strings.TrimSpace(s.buf.String())
	s.buf.Reset()
	if countLetters(rest) == 0 {
		return ""
	}
	return rest
}

func countLetters(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

// isNonTerminalDot reports whether a dot following text is an abbreviation or
// an ordinal/decimal ("3." in "am 3. Mai") rather than the end of a sentence.
func isNonTerminalDot(before string) bool {
	fields := strings.Fields(before)
	if len(fields) == 0 {
		return false
	}
	last := strings.ToLower(strings.TrimLeft(fields[len(fields)-1], "(\"'„“"))
	if abbreviations[last] {
		return true
	}
	allDigits := last != ""
	for _, r := range last {
		if !unicode.IsDigit(r) {
			allDigits = false
			break
		}
	}
	// German ordinals ("am 3. Mai") are common; a bare number at the end of a
	// sentence is rarer in short spoken replies.
	return allDigits && len(last) <= 2
}

// stageDirection matches "*lacht*"-style asides.
var stageDirection = regexp.MustCompile(`\*[^*]{1,40}\*`)

// Clean removes characters that a text-to-speech model would read literally
// or stumble over (markdown, emoji, stage directions in asterisks).
func Clean(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	s = stageDirection.ReplaceAllString(s, " ")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '*' || r == '_' || r == '#' || r == '`' || r == '~':
			continue
		case r >= 0x1F000 || (r >= 0x2600 && r <= 0x27BF) || r == 0xFE0F || r == 0x200D:
			continue
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
