package lexer

import "strings"

// CommandMode returns the parse mode for the output of the command typed on a
// prompt line, or ParseModeAuto when line is no prompt with a show command.
func CommandMode(line string) ParseMode {
	matches := promptPattern.FindStringSubmatch(strings.TrimSpace(line))
	if matches == nil {
		return ParseModeAuto
	}

	words := strings.Fields(matches[8])
	if matches[6] == "#" {
		// In configuration mode a plain "show" prints configuration.
		if len(words) == 0 || !abbreviates(words[0], "run", 2) {
			return ParseModeAuto
		}
		words = words[1:]
	}
	if len(words) < 2 || !abbreviates(words[0], "show", 2) {
		return ParseModeAuto
	}
	if abbreviates(words[1], "configuration", 4) {
		return ParseModeConfig
	}
	return ParseModeShow
}

// abbreviates reports whether word is command, or its start with at least
// minimum letters. JunOS accepts any unambiguous abbreviation.
func abbreviates(word, command string, minimum int) bool {
	return len(word) >= minimum && strings.HasPrefix(command, word)
}
