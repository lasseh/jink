package lexer

import (
	"regexp"
	"strings"
	"unicode"
)

// modeConfigSignals and modeShowSignals are scored against each other to pick a
// parse mode, so they must be specific: a false hit flips the colors of a whole
// block. They are matched against lowercased text.
var (
	modeConfigSignals = []string{"set ", "delete ", "{", "}", ";", "host-name", "policy-statement"}
	modeShowSignals   = []string{
		"establ", "idle", "2way",
		"inet.0", "inet6.0", "bgp.evpn",
		"flaps", "up/dn",
		"physical interface", "logical interface",
	}
)

// Text counts as JunOS when it has one of these. One match turns highlighting on
// for the rest of a pipe, so they are names that hardly occur elsewhere.
var (
	// junosWords holds single words and pairs of adjacent words.
	junosWords = wordSet(
		// Configuration.
		"routing-options", "routing-instances", "policy-options", "policy-statement",
		"forwarding-options", "class-of-service", "host-name", "vlan-id", "SECRET-DATA",
		"family inet", "family inet6", "family mpls", "family iso", "family evpn",
		"family ethernet-switching", "family vpls", "family bridge", "family ccc",
		// Show output.
		"bgp", "BGP", "ospf", "OSPF", "ospf3", "OSPF3", "Establ", "OutQ", "Up/Dwn",
		"inet.0", "inet6.0", "inet.3", "mpls.0", "Admin Link",
		"Physical interface", "Logical interface", "Hardware inventory",
		"JUNOS", "Junos",
	)

	// lineStarts holds what a line can begin with, besides a command and a
	// section ("set system") or a section and a brace ("system {").
	lineStarts = wordSet(
		"show configuration", "show route", "show version", "show arp", "show log",
		"request system", "request chassis", "request support",
		"isis {", "mpls {", "ldp {", "rsvp {", "lldp {", "rstp {",
	)

	sectionCommands = wordSet("set", "delete", "edit", "show", "activate", "deactivate")

	promptLinePattern = regexp.MustCompile(`^(\{[^}]+\})?(\[edit[^\]]*\])?\s*[\w.-]+@[\w.-]+[>#](\s|$)`)
	versionPattern    = regexp.MustCompile(`^\s*version\s+\d+\.\d+[\w.-]*;`)
)

func wordSet(words ...string) map[string]bool {
	set := make(map[string]bool, len(words))
	for _, word := range words {
		set[word] = true
	}
	return set
}

// IsJunOS reports whether text looks like JunOS configuration or show output.
// It expects text without escape sequences.
func IsJunOS(text string) bool {
	for line := range strings.SplitSeq(text, "\n") {
		if isJunOSLine(line) {
			return true
		}
	}
	return false
}

func isJunOSLine(line string) bool {
	if strings.HasPrefix(line, "[edit]") || strings.HasPrefix(line, "[edit ") ||
		strings.Contains(line, "@") && promptLinePattern.MatchString(line) ||
		strings.Contains(line, "version") && versionPattern.MatchString(line) {
		return true
	}

	words := strings.FieldsFunc(line, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(`,;()"'`, r)
	})
	// at returns word i without a trailing colon, or "" past the end.
	at := func(i int) string {
		if i >= len(words) {
			return ""
		}
		return strings.TrimSuffix(words[i], ":")
	}

	first := 0
	switch at(0) {
	case "+", "-", "run", "inactive":
		first = 1
	case "##":
		if at(1) == "Last" && (at(2) == "commit" || at(2) == "changed") {
			return true
		}
	}
	start, next := at(first), at(first+1)
	if sectionCommands[start] && sections[next] || sections[start] && next == "{" || lineStarts[start+" "+next] {
		return true
	}

	for i := range words {
		word, next := at(i), at(i+1)
		if junosWords[word] || junosWords[word+" "+next] || isJunOSInterface(word, i == first) {
			return true
		}
		if word == "unit" && unitNumberPattern.MatchString(next) && (at(i+2) == "{" || at(i+2) == "family") {
			return true
		}
	}
	return false
}

// isJunOSInterface reports whether word is an interface name that only JunOS
// uses. Others have lo0, em0 and vlan100 too, and "ae12" is also a group in a hex
// dump, so without a unit it has to start the line.
func isJunOSInterface(word string, startsLine bool) bool {
	if !isInterface(word) {
		return false
	}
	return strings.ContainsAny(word, "./") || strings.HasPrefix(word, "reth") ||
		strings.HasPrefix(word, "ae") && (startsLine || len(word) == len("ae0"))
}

// DetectMode picks a parse mode from the signals in text, or returns
// ParseModeAuto when text doesn't favor either mode. A lone show signal isn't
// enough, because words like "up" also appear in configuration.
func DetectMode(text string) ParseMode {
	// Sample first N chars for detection - enough to see headers/commands
	// without processing entire large configs
	sample := text
	if len(sample) > parseModeDetectionSampleSize {
		sample = sample[:parseModeDetectionSampleSize]
	}
	lower := strings.ToLower(sample)

	configScore := countSignals(lower, modeConfigSignals)
	showScore := countSignals(lower, modeShowSignals)

	// Tabular data pattern (multiple spaces between words) - strong indicator
	// worth 2 points since tabular output is very characteristic of show commands
	if tabularPattern.MatchString(sample) {
		showScore += 2
	}

	switch {
	case showScore >= 2 && showScore > configScore:
		return ParseModeShow
	case configScore > 0:
		return ParseModeConfig
	default:
		return ParseModeAuto
	}
}

func countSignals(text string, signals []string) int {
	count := 0
	for _, signal := range signals {
		if strings.Contains(text, signal) {
			count++
		}
	}
	return count
}

// isAlphanumeric checks if a byte is a letter or digit.
func isAlphanumeric(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
}
