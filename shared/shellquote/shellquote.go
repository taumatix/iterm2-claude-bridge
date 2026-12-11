// Package shellquote renders strings as single words for a POSIX shell.
//
// Two places in this program build a command line that a shell parses before
// the intended program sees it: the remote half of an ssh command, and the hook
// command written into Claude Code's settings.json. In both, a string that came
// from somewhere else — a tmux session name reported by another machine, a path
// a user passed on the command line — must arrive as exactly one argument.
package shellquote

import "strings"

// safe lists the bytes that need no quoting anywhere in a POSIX shell word.
//
// It is an allowlist, not a list of metacharacters to escape. The difference
// matters: with a denylist, a byte nobody thought of is passed through bare, and
// the cost of being wrong is a remote-supplied string becoming shell syntax.
// With an allowlist the same oversight only means a redundant pair of quotes.
//
// Every byte outside this set is quoted, including ones that are harmless in
// argument position (`~`, `#`, `=` beyond the first word). Quoting a byte that
// did not need it changes nothing about what the command does.
const safe = "ABCDEFGHIJKLMNOPQRSTUVWXYZ" +
	"abcdefghijklmnopqrstuvwxyz" +
	"0123456789" +
	"%+,-./:=@_"

// Word renders s so a POSIX shell hands the command exactly one argument equal
// to s, byte for byte.
//
// Single quotes disable every expansion — parameter, command, arithmetic,
// globbing, tilde and history. The one byte they cannot carry is a single quote,
// which is closed, escaped outside the quotes, and reopened.
func Word(s string) string {
	if s == "" {
		// Without this an empty string would vanish from the command line rather
		// than being passed as an empty argument.
		return "''"
	}
	if isSafe(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Words renders each of ss as a shell word and joins them with spaces.
func Words(ss ...string) string {
	quoted := make([]string, len(ss))
	for i, s := range ss {
		quoted[i] = Word(s)
	}
	return strings.Join(quoted, " ")
}

// isSafe reports whether every byte of s is in the allowlist.
//
// Indexed by byte rather than ranged over as runes on purpose: a multi-byte rune
// has no byte in the allowlist, so any non-ASCII string is quoted. That is the
// conservative answer, and it keeps the check independent of whether s is valid
// UTF-8 at all.
func isSafe(s string) bool {
	for i := 0; i < len(s); i++ {
		if !strings.ContainsRune(safe, rune(s[i])) {
			return false
		}
	}
	return true
}

// FirstWord splits a shell command line into its first word, with quoting
// removed, and the raw text after it. ok is false for an empty line or one whose
// first word has an unterminated quote.
//
// It reads the quoting Word writes and the plain forms a person types: single
// quotes, double quotes (without expansion) and a backslash outside quotes. It
// does not expand anything, so a word that holds `$HOME` comes back as the
// literal text.
func FirstWord(s string) (word, rest string, ok bool) {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i == len(s) {
		return "", "", false
	}
	var b strings.Builder
	for i < len(s) {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n':
			return b.String(), s[i:], true
		case c == '\'':
			end := strings.IndexByte(s[i+1:], '\'')
			if end < 0 {
				return "", "", false
			}
			b.WriteString(s[i+1 : i+1+end])
			i += end + 2
		case c == '"':
			i++
			for {
				if i >= len(s) {
					return "", "", false
				}
				if s[i] == '"' {
					i++
					break
				}
				if s[i] == '\\' && i+1 < len(s) && strings.IndexByte("$`\"\\\n", s[i+1]) >= 0 {
					i++
				}
				b.WriteByte(s[i])
				i++
			}
		case c == '\\':
			if i+1 >= len(s) {
				return "", "", false
			}
			b.WriteByte(s[i+1])
			i += 2
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String(), "", true
}
