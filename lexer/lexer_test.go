package lexer

import (
	"slices"
	"strings"
	"testing"
)

func TestTokenizeCommands(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"set", TokenCommand},
		{"delete", TokenCommand},
		{"deactivate", TokenCommand},
		{"activate", TokenCommand},
		{"edit", TokenCommand},
		{"show", TokenCommand},
		{"request", TokenCommand},
		{"commit", TokenCommand},
		{"rollback", TokenCommand},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeSections(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"system", TokenSection},
		{"interfaces", TokenSection},
		{"protocols", TokenSection},
		{"routing-options", TokenSection},
		{"policy-options", TokenSection},
		{"firewall", TokenSection},
		{"security", TokenSection},
		{"vlans", TokenSection},
		{"groups", TokenSection},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeProtocols(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"ospf", TokenProtocol},
		{"bgp", TokenProtocol},
		{"isis", TokenProtocol},
		{"ldp", TokenProtocol},
		{"mpls", TokenProtocol},
		{"tcp", TokenProtocol},
		{"udp", TokenProtocol},
		{"icmp", TokenProtocol},
		{"inet", TokenProtocol},
		{"inet6", TokenProtocol},
		{"lldp", TokenProtocol},
		{"lacp", TokenProtocol},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeActions(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"accept", TokenAction},
		{"reject", TokenAction},
		{"discard", TokenAction},
		{"deny", TokenAction},
		{"permit", TokenAction},
		{"next-hop", TokenAction},
		{"community", TokenAction},
		{"log", TokenAction},
		{"count", TokenAction},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeInterfaces(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		// Physical interfaces
		{"ge-0/0/0", TokenInterface},
		{"ge-0/0/1", TokenInterface},
		{"xe-0/0/0", TokenInterface},
		{"xe-1/2/3", TokenInterface},
		{"et-0/0/0", TokenInterface},
		{"fe-0/0/0", TokenInterface},
		// With units
		{"ge-0/0/0.0", TokenInterface},
		{"ge-0/0/0.100", TokenInterface},
		{"xe-1/0/0.999", TokenInterface},
		// Aggregated/logical
		{"ae0", TokenInterface},
		{"ae1", TokenInterface},
		{"ae15", TokenInterface},
		{"lo0", TokenInterface},
		{"lo0.0", TokenInterface},
		{"irb", TokenInterface},
		{"irb.100", TokenInterface},
		{"em0", TokenInterface},
		{"me0", TokenInterface},
		{"vlan", TokenInterface},
		{"vlan.100", TokenInterface},
		// Special
		{"all", TokenInterface},
		// Channelized
		{"ge-0/0/0:0", TokenInterface},
		{"ge-0/0/0:1", TokenInterface},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeIPv4(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"192.168.1.1", TokenIPv4},
		{"10.0.0.1", TokenIPv4},
		{"172.16.0.1", TokenIPv4},
		{"255.255.255.255", TokenIPv4},
		{"0.0.0.0", TokenIPv4},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeIPv4Prefix(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"192.168.1.0/24", TokenIPv4Prefix},
		{"10.0.0.0/8", TokenIPv4Prefix},
		{"172.16.0.0/12", TokenIPv4Prefix},
		{"0.0.0.0/0", TokenIPv4Prefix},
		{"192.168.1.1/32", TokenIPv4Prefix},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeIPv6(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"2001:db8::1", TokenIPv6},
		{"::1", TokenIPv6},
		{"fe80::1", TokenIPv6},
		{"2001:db8:85a3::8a2e:370:7334", TokenIPv6},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeIPv6Prefix(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"2001:db8::/32", TokenIPv6Prefix},
		{"::/0", TokenIPv6Prefix},
		{"fe80::/10", TokenIPv6Prefix},
		{"2001:db8::1/128", TokenIPv6Prefix},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeComments(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected TokenType
	}{
		{"line comment", "# this is a comment", TokenComment},
		{"annotation", "## Last commit: 2024-01-01", TokenAnnotation},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tokens[0].Type)
			}
			if tokens[0].Value != tt.input {
				t.Errorf("expected value %q, got %q", tt.input, tokens[0].Value)
			}
		})
	}
}

func TestTokenizeBlockComment(t *testing.T) {
	input := "/* block comment */"
	l := New(input)
	tokens := l.Tokenize()
	if len(tokens) != 1 {
		t.Fatalf("expected 1 token, got %d", len(tokens))
	}
	if tokens[0].Type != TokenComment {
		t.Errorf("expected TokenComment, got %v", tokens[0].Type)
	}
}

func TestTokenizeStrings(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"double quoted", `"hello world"`},
		{"single quoted", `'hello world'`},
		{"with spaces", `"Uplink to ISP"`},
		{"empty", `""`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != TokenString {
				t.Errorf("expected TokenString, got %v", tokens[0].Type)
			}
			if tokens[0].Value != tt.input {
				t.Errorf("expected value %q, got %q", tt.input, tokens[0].Value)
			}
		})
	}
}

func TestTokenizeBraces(t *testing.T) {
	input := "{}"
	l := New(input)
	tokens := l.Tokenize()
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}
	if tokens[0].Type != TokenBrace || tokens[0].Value != "{" {
		t.Errorf("expected opening brace, got %v %q", tokens[0].Type, tokens[0].Value)
	}
	if tokens[1].Type != TokenBrace || tokens[1].Value != "}" {
		t.Errorf("expected closing brace, got %v %q", tokens[1].Type, tokens[1].Value)
	}
}

func TestTokenizeSemicolon(t *testing.T) {
	input := ";"
	l := New(input)
	tokens := l.Tokenize()
	if len(tokens) != 1 {
		t.Fatalf("expected 1 token, got %d", len(tokens))
	}
	if tokens[0].Type != TokenSemicolon {
		t.Errorf("expected TokenSemicolon, got %v", tokens[0].Type)
	}
}

func TestTokenizeWildcards(t *testing.T) {
	tests := []struct {
		input string
	}{
		{"<*>"},
		{"<ge-*>"},
		{"*"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != TokenWildcard {
				t.Errorf("expected TokenWildcard, got %v", tokens[0].Type)
			}
		})
	}
}

func TestTokenizeNumbers(t *testing.T) {
	tests := []struct {
		input string
	}{
		{"100"},
		{"1000"},
		{"65535"},
		{"10g"},
		{"100m"},
		{"1G"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != TokenNumber {
				t.Errorf("expected TokenNumber for %q, got %v", tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeCommunity(t *testing.T) {
	tests := []struct {
		input string
	}{
		{"65000:100"},
		{"65001:1"},
		{"100:200"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != TokenCommunity {
				t.Errorf("expected TokenCommunity for %q, got %v", tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeASN(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"AS65000", TokenASN},
		{"AS1", TokenASN},
		{"as65001", TokenASN},
		{"As12345", TokenASN},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeUnit(t *testing.T) {
	// Unit numbers should be classified as TokenUnit after "unit" keyword
	input := "unit 100"
	l := New(input)
	tokens := l.Tokenize()

	// Should have: unit, space, 100
	foundUnit := false
	for i, tok := range tokens {
		if tok.Type == TokenKeyword && tok.Value == "unit" {
			// Next non-whitespace should be TokenUnit
			for j := i + 1; j < len(tokens); j++ {
				if tokens[j].Type != TokenText {
					if tokens[j].Type != TokenUnit {
						t.Errorf("expected TokenUnit after 'unit', got %v", tokens[j].Type)
					}
					foundUnit = true
					break
				}
			}
			break
		}
	}
	if !foundUnit {
		t.Error("did not find TokenUnit in output")
	}
}

func TestTokenizeFullLine(t *testing.T) {
	input := "set interfaces ge-0/0/0 unit 0 family inet address 192.168.1.1/24;"

	l := New(input)
	tokens := l.Tokenize()

	expected := []struct {
		tokenType TokenType
		value     string
	}{
		{TokenCommand, "set"},
		{TokenText, " "},
		{TokenSection, "interfaces"},
		{TokenText, " "},
		{TokenInterface, "ge-0/0/0"},
		{TokenText, " "},
		{TokenKeyword, "unit"},
		{TokenText, " "},
		{TokenUnit, "0"},
		{TokenText, " "},
		{TokenKeyword, "family"},
		{TokenText, " "},
		{TokenProtocol, "inet"},
		{TokenText, " "},
		{TokenKeyword, "address"},
		{TokenText, " "},
		{TokenIPv4Prefix, "192.168.1.1/24"},
		{TokenSemicolon, ";"},
	}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}

	for i, exp := range expected {
		if tokens[i].Type != exp.tokenType {
			t.Errorf("token %d: expected type %v, got %v (value: %q)", i, exp.tokenType, tokens[i].Type, tokens[i].Value)
		}
		if tokens[i].Value != exp.value {
			t.Errorf("token %d: expected value %q, got %q", i, exp.value, tokens[i].Value)
		}
	}
}

func TestTokenizeHierarchicalConfig(t *testing.T) {
	input := `system {
    host-name router;
}`

	l := New(input)
	tokens := l.Tokenize()

	// Should have: system, space, {, newline+spaces, host-name, space, router, ;, newline, }
	hasSection := false
	hasKeyword := false
	hasBraces := false

	for _, tok := range tokens {
		if tok.Type == TokenSection && tok.Value == "system" {
			hasSection = true
		}
		if tok.Type == TokenKeyword && tok.Value == "host-name" {
			hasKeyword = true
		}
		if tok.Type == TokenBrace {
			hasBraces = true
		}
	}

	if !hasSection {
		t.Error("expected to find section 'system'")
	}
	if !hasKeyword {
		t.Error("expected to find keyword 'host-name'")
	}
	if !hasBraces {
		t.Error("expected to find braces")
	}
}

func TestTokenizeKeywords(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"host-name", TokenKeyword},
		{"description", TokenKeyword},
		{"address", TokenKeyword},
		{"unit", TokenKeyword},
		{"family", TokenKeyword},
		{"vlan-id", TokenKeyword},
		{"neighbor", TokenKeyword},
		{"group", TokenKeyword},
		{"filter", TokenKeyword},
		{"term", TokenKeyword},
		{"from", TokenKeyword},
		{"then", TokenKeyword},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeMAC(t *testing.T) {
	tests := []struct {
		input string
	}{
		{"00:11:22:33:44:55"},
		{"aa:bb:cc:dd:ee:ff"},
		{"AA:BB:CC:DD:EE:FF"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != TokenMAC {
				t.Errorf("expected TokenMAC for %q, got %v", tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenPosition(t *testing.T) {
	input := "set\ndelete"
	l := New(input)
	tokens := l.Tokenize()

	// set is on line 1
	if tokens[0].Line != 1 {
		t.Errorf("expected line 1 for 'set', got %d", tokens[0].Line)
	}

	// Find 'delete' token (skip whitespace)
	for _, tok := range tokens {
		if tok.Value == "delete" {
			if tok.Line != 2 {
				t.Errorf("expected line 2 for 'delete', got %d", tok.Line)
			}
			break
		}
	}
}

func TestEmptyInput(t *testing.T) {
	l := New("")
	tokens := l.Tokenize()
	if len(tokens) != 0 {
		t.Errorf("expected 0 tokens for empty input, got %d", len(tokens))
	}
}

func TestWhitespaceOnly(t *testing.T) {
	l := New("   \t\n  ")
	tokens := l.Tokenize()
	// Should get whitespace tokens
	for _, tok := range tokens {
		if tok.Type != TokenText {
			t.Errorf("expected TokenText for whitespace, got %v", tok.Type)
		}
	}
}

// ==================== Show Output Tests ====================

func TestTokenizeStatesGood(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"Up", TokenStateGood},
		{"up", TokenStateGood},
		{"Establ", TokenStateGood},
		{"establ", TokenStateGood},
		{"established", TokenStateGood},
		{"Established", TokenStateGood},
		{"Full", TokenStateGood},
		{"full", TokenStateGood},
		{"Master", TokenStateGood},
		{"master", TokenStateGood},
		{"Primary", TokenStateGood},
		{"Enabled", TokenStateGood},
		{"ok", TokenStateGood},
		{"online", TokenStateGood},
		{"running", TokenStateGood},
		{"ready", TokenStateGood},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			l.SetParseMode(ParseModeShow)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeStatesBad(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"Down", TokenStateBad},
		{"down", TokenStateBad},
		{"Idle", TokenStateBad},
		{"idle", TokenStateBad},
		{"Active", TokenStateBad}, // BGP Active state = not established
		{"active", TokenStateBad},
		{"Connect", TokenStateBad},
		{"connect", TokenStateBad},
		{"OpenSent", TokenStateBad},
		{"opensent", TokenStateBad},
		{"OpenConfirm", TokenStateBad},
		{"failed", TokenStateBad},
		{"error", TokenStateBad},
		{"offline", TokenStateBad},
		{"disabled", TokenStateBad},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			l.SetParseMode(ParseModeShow)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeStatesWarning(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"Init", TokenStateWarning},
		{"init", TokenStateWarning},
		{"2Way", TokenStateWarning},
		{"2way", TokenStateWarning},
		{"ExStart", TokenStateWarning},
		{"exstart", TokenStateWarning},
		{"Exchange", TokenStateWarning},
		{"exchange", TokenStateWarning},
		{"Loading", TokenStateWarning},
		{"loading", TokenStateWarning},
		{"flapping", TokenStateWarning},
		{"pending", TokenStateWarning},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			l.SetParseMode(ParseModeShow)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeStatesNeutral(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"inactive", TokenStateNeutral},
		{"standby", TokenStateNeutral},
		{"backup", TokenStateNeutral},
		{"n/a", TokenStateNeutral},
		{"none", TokenStateNeutral},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			l.SetParseMode(ParseModeShow)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeTimeDurations(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"1w", TokenTimeDuration},
		{"2d", TokenTimeDuration},
		{"3h", TokenTimeDuration},
		{"45m", TokenTimeDuration},
		{"30s", TokenTimeDuration},
		{"1w2d", TokenTimeDuration},
		{"1w2d3h", TokenTimeDuration},
		{"0:45", TokenTimeDuration},
		{"0:45:30", TokenTimeDuration},
		{"12:00:00", TokenTimeDuration},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			l.SetParseMode(ParseModeShow)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeTableNames(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"inet.0", TokenTableName},
		{"inet.0:", TokenTableName},
		{"inet6.0", TokenTableName},
		{"mpls.0", TokenTableName},
		{"bgp.0", TokenTableName},
		{"l2vpn.0", TokenTableName},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			l.SetParseMode(ParseModeShow)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeStatusSymbols(t *testing.T) {
	// Note: "*" is handled specially as TokenWildcard in the scanner
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"+", TokenStatusSymbol},
		{"-", TokenStatusSymbol},
		{">", TokenStatusSymbol},
		{"B", TokenStatusSymbol},
		{"O", TokenStatusSymbol},
		{"S", TokenStatusSymbol},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			l.SetParseMode(ParseModeShow)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestTokenizeColumnHeaders(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"Neighbor", TokenColumnHeader},
		{"neighbor", TokenColumnHeader},
		{"Peer", TokenColumnHeader},
		{"State", TokenColumnHeader},
		{"Interface", TokenColumnHeader},
		{"Admin", TokenColumnHeader},
		{"Link", TokenColumnHeader},
		{"Flaps", TokenColumnHeader},
		{"OutQ", TokenColumnHeader},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			l.SetParseMode(ParseModeShow)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestParseModeDetection(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected ParseMode
	}{
		{
			name:     "config set style",
			input:    "set interfaces ge-0/0/0 unit 0 family inet",
			expected: ParseModeConfig,
		},
		{
			name:     "config hierarchical",
			input:    "system {\n    host-name router;\n}",
			expected: ParseModeConfig,
		},
		{
			name:     "bgp summary with states",
			input:    "Peer                     AS      InPkt     OutPkt    State\n10.0.0.1              65001       1234       5678    Establ",
			expected: ParseModeShow,
		},
		{
			name:     "interface terse",
			input:    "Interface               Admin Link Proto    Local\nge-0/0/0                up    up",
			expected: ParseModeShow,
		},
		{
			name:     "ospf neighbor state",
			input:    "Address          Interface              State\n10.0.0.2         ge-0/0/0.0             Full",
			expected: ParseModeShow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			mode := l.detectParseMode()
			if mode != tt.expected {
				t.Errorf("expected mode %v, got %v", tt.expected, mode)
			}
		})
	}
}

func TestSetParseMode(t *testing.T) {
	l := New("up")

	// Default mode should be Auto
	if l.GetParseMode() != ParseModeAuto {
		t.Errorf("expected default mode ParseModeAuto, got %v", l.GetParseMode())
	}

	// Set to Show mode
	l.SetParseMode(ParseModeShow)
	if l.GetParseMode() != ParseModeShow {
		t.Errorf("expected ParseModeShow, got %v", l.GetParseMode())
	}

	// In show mode, "up" should be StateGood
	tokens := l.Tokenize()
	if len(tokens) != 1 || tokens[0].Type != TokenStateGood {
		t.Errorf("expected TokenStateGood for 'up' in show mode")
	}
}

func TestPromptTokenReconstruction(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "prompt with trailing space no command",
			input: "user@router> ",
		},
		{
			name:  "prompt with command",
			input: "user@router> show route",
		},
		{
			name:  "config prompt with trailing space",
			input: "user@router# ",
		},
		{
			name:  "prompt with carriage return prefix",
			input: "\ruser@router> ",
		},
		{
			name:  "prompt with edit prefix",
			input: "[edit]user@router# ",
		},
		{
			name:  "prompt no trailing space no command",
			input: "user@router>",
		},
		{
			name:  "prompt with command and trailing space",
			input: "user@router> show route ",
		},
		{
			name:  "prompt with command and CRLF",
			input: "user@router> show route\r\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tokens := l.Tokenize()

			// Reconstruct by concatenating all token values
			var reconstructed string
			for _, tok := range tokens {
				reconstructed += tok.Value
			}

			if reconstructed != tt.input {
				t.Errorf("token reconstruction mismatch:\n  input:         %q\n  reconstructed: %q\n  tokens: %v",
					tt.input, reconstructed, tokens)
			}
		})
	}
}

func TestPositionalFallback(t *testing.T) {
	// Unrecognized words should get keyword/value classification based on
	// line position instead of falling through as plain identifiers.
	input := `security {
    ike {
        proposal IKE-PROPOSAL {
            authentication-method pre-shared-keys;
            dh-group group14;
            encryption-algorithm aes-256-cbc;
            lifetime-seconds 28800;
        }
    }
}`

	l := New(input)
	tokens := l.Tokenize()

	// Build a map of word → token type for easy lookup
	wordTypes := make(map[string]TokenType)
	for _, tok := range tokens {
		if tok.Type != TokenText && tok.Type != TokenBrace && tok.Type != TokenSemicolon {
			wordTypes[tok.Value] = tok.Type
		}
	}

	// Words already in maps should keep their classification
	if wordTypes["security"] != TokenSection {
		t.Errorf("expected TokenSection for 'security', got %v", wordTypes["security"])
	}
	if wordTypes["ike"] != TokenProtocol {
		t.Errorf("expected TokenProtocol for 'ike', got %v", wordTypes["ike"])
	}
	if wordTypes["proposal"] != TokenKeyword {
		t.Errorf("expected TokenKeyword for 'proposal', got %v", wordTypes["proposal"])
	}

	// First unrecognized word on a line should be classified as keyword
	if wordTypes["authentication-method"] != TokenKeyword {
		t.Errorf("expected TokenKeyword for 'authentication-method', got %v", wordTypes["authentication-method"])
	}
	if wordTypes["dh-group"] != TokenKeyword {
		t.Errorf("expected TokenKeyword for 'dh-group', got %v", wordTypes["dh-group"])
	}
	if wordTypes["encryption-algorithm"] != TokenKeyword {
		t.Errorf("expected TokenKeyword for 'encryption-algorithm', got %v", wordTypes["encryption-algorithm"])
	}
	if wordTypes["lifetime-seconds"] != TokenKeyword {
		t.Errorf("expected TokenKeyword for 'lifetime-seconds', got %v", wordTypes["lifetime-seconds"])
	}

	// Subsequent unrecognized words on the same line should be classified as value
	if wordTypes["pre-shared-keys"] != TokenValue {
		t.Errorf("expected TokenValue for 'pre-shared-keys', got %v", wordTypes["pre-shared-keys"])
	}
	if wordTypes["group14"] != TokenValue {
		t.Errorf("expected TokenValue for 'group14', got %v", wordTypes["group14"])
	}
	if wordTypes["aes-256-cbc"] != TokenValue {
		t.Errorf("expected TokenValue for 'aes-256-cbc', got %v", wordTypes["aes-256-cbc"])
	}

	// Names after recognized keywords on { lines should be values
	if wordTypes["IKE-PROPOSAL"] != TokenValue {
		t.Errorf("expected TokenValue for 'IKE-PROPOSAL', got %v", wordTypes["IKE-PROPOSAL"])
	}

	// Numbers should still be classified as numbers (shared patterns take priority)
	if wordTypes["28800"] != TokenNumber {
		t.Errorf("expected TokenNumber for '28800', got %v", wordTypes["28800"])
	}
}

func TestPositionalFallbackDoesNotAffectShowMode(t *testing.T) {
	// Show mode should not use positional fallback
	input := "someunknownword anotherword"
	l := New(input)
	l.SetParseMode(ParseModeShow)
	tokens := l.Tokenize()

	for _, tok := range tokens {
		if tok.Type == TokenKeyword || tok.Type == TokenValue {
			t.Errorf("show mode should not produce TokenKeyword/TokenValue via fallback, got %v for %q", tok.Type, tok.Value)
		}
	}
}

func TestShowModePreservesSharedPatterns(t *testing.T) {
	// IPs and interfaces should still work in show mode
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"192.168.1.1", TokenIPv4},
		{"10.0.0.0/24", TokenIPv4Prefix},
		{"ge-0/0/0", TokenInterface},
		{"ae0", TokenInterface},
		{"65001", TokenNumber},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			l.SetParseMode(ParseModeShow)
			tokens := l.Tokenize()
			if len(tokens) != 1 {
				t.Fatalf("expected 1 token, got %d", len(tokens))
			}
			if tokens[0].Type != tt.expected {
				t.Errorf("expected %v for %q in show mode, got %v", tt.expected, tt.input, tokens[0].Type)
			}
		})
	}
}

func TestIsPrompt(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"user@router>", true},
		{"[edit] user@router#", true},
		{"{master:0}[edit] admin@core-sw1#", true},
		{"  user@router> show interfaces", true},
		{"user@router# set system host-name foo", true},
		{"just some plain text", false},
		{"user@router with no prompt char", false},
		{"@host>", false},
		{"set system host-name foo", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := IsPrompt(tt.input); got != tt.want {
				t.Errorf("IsPrompt(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestScanDiffLine(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		firstType TokenType
		firstVal  string
	}{
		{"edit context", "[edit interfaces]", TokenDiffContext, "[edit interfaces]"},
		{"edit at eof", "[edit", TokenDiffContext, "[edit"},
		{"diff add", "+ unit 0;", TokenDiffAdd, "+"},
		{"diff remove", "- mtu 1500;", TokenDiffRemove, "-"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := New(tt.input).Tokenize()
			if len(tokens) == 0 {
				t.Fatal("expected at least one token")
			}
			if tokens[0].Type != tt.firstType {
				t.Errorf("first token = %v, want %v", tokens[0].Type, tt.firstType)
			}
			if tokens[0].Value != tt.firstVal {
				t.Errorf("first token value = %q, want %q", tokens[0].Value, tt.firstVal)
			}
		})
	}

	// A '+' not followed by whitespace is not a diff line.
	tokens := New("+nospace").Tokenize()
	if len(tokens) > 0 && (tokens[0].Type == TokenDiffAdd || tokens[0].Type == TokenDiffRemove) {
		t.Errorf("'+nospace' should not be classified as a diff line, got %v", tokens[0].Type)
	}
}

func TestTokenTypeString(t *testing.T) {
	// Every defined token constant must have a non-empty, non-"Unknown" name.
	for tt := TokenText; tt <= TokenDiffContext; tt++ {
		s := tt.String()
		if s == "" {
			t.Errorf("TokenType(%d).String() is empty", tt)
		}
		if s == "Unknown" {
			t.Errorf("TokenType(%d).String() = %q, missing a case", tt, s)
		}
	}

	// Out-of-range values fall back to "Unknown".
	if got := TokenType(999).String(); got != "Unknown" {
		t.Errorf("TokenType(999).String() = %q, want \"Unknown\"", got)
	}
}

func TestPerLineStateResetOnNewline(t *testing.T) {
	// A value keyword left dangling at the end of a line must not cause the
	// following line to be swallowed whole as a single value token.
	t.Run("expectingValue does not leak across newline", func(t *testing.T) {
		tokens := New("host-name\nfoo bar;").Tokenize()
		for _, tok := range tokens {
			if strings.Contains(tok.Value, "foo bar") {
				t.Fatalf("second line was swallowed as one value token: %q", tok.Value)
			}
		}
	})

	// A "unit" keyword at end of line must not classify a number on the next
	// line as a unit number.
	t.Run("expectingUnit does not leak across newline", func(t *testing.T) {
		tokens := New("unit\n5").Tokenize()
		for _, tok := range tokens {
			if tok.Value == "5" && tok.Type == TokenUnit {
				t.Fatal("number on next line wrongly classified as TokenUnit")
			}
		}
	})

	// Newlines consumed inside a token (block comment, string, wildcard)
	// must reset line state just like newlines in whitespace.
	t.Run("state does not leak through a multi-line block comment", func(t *testing.T) {
		tokens := New("description /* x\n*/ foo bar").Tokenize()
		for _, tok := range tokens {
			if strings.Contains(tok.Value, "foo bar") {
				t.Fatalf("second line was swallowed as one value token: %q", tok.Value)
			}
		}
	})
}

func tokenTypeOf(t *testing.T, tokens []Token, value string) TokenType {
	t.Helper()
	for _, tok := range tokens {
		if tok.Value == value {
			return tok.Type
		}
	}
	t.Fatalf("no token %q in %v", value, tokens)
	return TokenText
}

func TestFirstWordAfterLeadingToken(t *testing.T) {
	tests := []struct {
		name  string
		input string
		word  string
		want  TokenType
	}{
		{"after string", `"quoted" word`, "word", TokenValue},
		{"after wildcard", "<*> word", "word", TokenValue},
		{"after star", "* word", "word", TokenValue},
		{"after block comment", "/* note */ word", "word", TokenKeyword},
		{"at line start", "word next", "word", TokenKeyword},
		{"on the next line", "\"quoted\" one\nword", "word", TokenKeyword},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lex := New(tt.input)
			lex.SetParseMode(ParseModeConfig)
			if got := tokenTypeOf(t, lex.Tokenize(), tt.word); got != tt.want {
				t.Errorf("%q in %q: got %v, want %v", tt.word, tt.input, got, tt.want)
			}
		})
	}
}

func TestPromptTokensRebuildInput(t *testing.T) {
	inputs := []string{
		"user@r>",
		"user@r>\n",
		"user@r> \r\n",
		"user@r> show",
		"user@r> show \n",
		"user@r> show route \r",
		"\ruser@r> show\n",
		"{master:0}[edit]user@r# set system",
		"[edit interfaces]\nuser@r#\n",
		"description 0 ",
		"description link to core \t;\n",
	}

	for _, input := range inputs {
		var got strings.Builder
		for _, tok := range New(input).Tokenize() {
			got.WriteString(tok.Value)
		}
		if got.String() != input {
			t.Errorf("tokens rebuild %q as %q", input, got.String())
		}
	}
}

func TestPromptCommandPositions(t *testing.T) {
	tests := []struct {
		name  string
		input string
		value string
		line  int
		col   int
	}{
		{"command after prompt", "user@r> show route", "route", 1, 14},
		{"edit prefix", "[edit]user@r# set system", "system", 1, 19},
		{"prompt after newline", "[edit]\nuser@r# set", "set", 2, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, tok := range New(tt.input).Tokenize() {
				if tok.Value != tt.value {
					continue
				}
				if tok.Line != tt.line || tok.Column != tt.col {
					t.Errorf("%q at %d:%d, want %d:%d", tt.value, tok.Line, tok.Column, tt.line, tt.col)
				}
				return
			}
			t.Fatalf("no token %q", tt.value)
		})
	}
}

func TestPromptCommandIsNotALineStart(t *testing.T) {
	// A leading + or - only marks a diff at the start of a line.
	tokens := New("user@r> + foo").Tokenize()
	if got := tokenTypeOf(t, tokens, "+"); got == TokenDiffAdd {
		t.Errorf("+ after a prompt classified as %v", got)
	}
}

func TestDetectMode(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  ParseMode
	}{
		{"show table", "Peer   AS   InPkt   OutPkt\n10.0.0.1  65001  1  2", ParseModeShow},
		{"two show signals", "Physical interface: ge-0/0/0, flaps 3", ParseModeShow},
		{"config", "set system host-name r1", ParseModeConfig},
		{"config beats a lone show signal", "description idle; ", ParseModeConfig},
		{"one show signal is not enough", "10.0.0.1 65001 Establ", ParseModeAuto},
		{"no signal", "ge-0/0/0 up", ParseModeAuto},
		{"empty", "", ParseModeAuto},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectMode(tt.input); got != tt.want {
				t.Errorf("DetectMode(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsJunOS(t *testing.T) {
	positives := []string{
		"set interfaces ge-0/0/0",
		"delete system services",
		"+ set system host-name r1",
		"show configuration",
		"run show route",
		"edit protocols bgp",
		"interfaces {",
		"system {",
		"    snmp {",
		"inactive: protocols {",
		"routing-options {",
		"family inet",
		"ge-0/0/0 {",
		"unit 0 {",
		"## Last commit",
		"version 21.4R3.5;",
		"ospf area 0.0.0.0",
		"bgp group external",
		"text\nuser@r1> show version\n",
		"first.last@r1> ",
		"[edit interfaces]",
		"Junos: 21.4R3.5",
		"JUNOS OS Kernel 64-bit  [20220707]",
		"Physical interface: ge-0/0/0, Enabled",
		"ae12                    up    up",
		"    ae12 {",
		"Interface ae0 flapped",
		"inet.0: 25 destinations, 30 routes",
		"Hardware inventory:",
	}

	for _, input := range positives {
		if !IsJunOS(input) {
			t.Errorf("should recognize %q as JunOS config", input)
		}
	}

	negatives := []string{
		"Hello world",
		"This is plain text",
		"SELECT * FROM users",
		"function main() {}",
		"import os",
		"Michael reset the edge-case group",
		"unit tests are idle, the queue is full",
		"#include <stdio.h>\nint main() {\n  return 0;\n}",
		"## Installation",
		"set -e",
		"show the neighbor state: ok",
		"http {\n  server {",
		"Author <first.last@example.com>",
		"lo0: flags=8049<UP,LOOPBACK> mtu 16384",
		"id d3f1-ae12-44",
		"00000010: ae12 3f4e 0a0b",
		"key : value",
	}

	for _, input := range negatives {
		if IsJunOS(input) {
			t.Errorf("should NOT recognize %q as JunOS config", input)
		}
	}
}

func TestPromptTrailingNewlineIsItsOwnToken(t *testing.T) {
	// An unterminated wildcard runs to the end of its input, which must stop
	// at the end of the command.
	tokens := New("user@r> show <x\n").Tokenize()
	last := tokens[len(tokens)-1]
	if last.Type != TokenText || last.Value != "\n" {
		t.Errorf("last token = %v %q, want Text \"\\n\"", last.Type, last.Value)
	}
	if prev := tokens[len(tokens)-2]; prev.Value != "<x" {
		t.Errorf("wildcard token = %q, want \"<x\"", prev.Value)
	}
}

func TestKeywordTablesDoNotOverlap(t *testing.T) {
	// classifyConfigWord uses the first table that has the word, so a second
	// entry would never take effect.
	seen := make(map[string]int)
	for i, table := range []map[string]bool{commands, sections, protocols, actions, keywords} {
		for word := range table {
			if first, dup := seen[word]; dup {
				t.Errorf("%q is in tables %d and %d", word, first, i)
			}
			seen[word] = i
		}
	}
	for word := range valueKeywords {
		if !keywords[word] {
			t.Errorf("value keyword %q is not in keywords", word)
		}
	}
}

func TestUnclosedBlockComment(t *testing.T) {
	for _, input := range []string{"/*", "/* a", "/* a *", "/*/"} {
		tokens := New(input).Tokenize()
		if len(tokens) != 1 || tokens[0].Type != TokenComment || tokens[0].Value != input {
			t.Errorf("%q: got %v, want one comment", input, tokens)
		}
	}
}

func TestSetParseModeAutoDetects(t *testing.T) {
	lex := New("inet.0: 5 destinations, flaps 3")
	lex.SetParseMode(ParseModeAuto)
	lex.Tokenize()
	if got := lex.GetParseMode(); got != ParseModeShow {
		t.Errorf("mode = %v, want show", got)
	}
}

func TestCommandMode(t *testing.T) {
	tests := map[string]ParseMode{
		"user@r1> show interfaces terse":            ParseModeShow,
		"user@r1> show int":                         ParseModeShow,
		"user@r1> sh route | match 10":              ParseModeShow,
		"{master:0}user@r1> show version":           ParseModeShow,
		"user@r1> show connections":                 ParseModeShow,
		"user@r1> show configuration system":        ParseModeConfig,
		"user@r1> show conf | display set":          ParseModeConfig,
		"user@r1# run show ospf neighbor":           ParseModeShow,
		"user@r1# run show configuration":           ParseModeConfig,
		"user@r1# show interfaces":                  ParseModeAuto,
		"user@r1# show | compare":                   ParseModeAuto,
		"user@r1> show":                             ParseModeAuto,
		"user@r1> s int":                            ParseModeAuto,
		"user@r1> showroute x":                      ParseModeAuto,
		"user@r1> ":                                 ParseModeAuto,
		"user@r1# ":                                 ParseModeAuto,
		"show interfaces":                           ParseModeAuto,
		"mail user@example.com about show versions": ParseModeAuto,
	}
	for line, want := range tests {
		if got := CommandMode(line); got != want {
			t.Errorf("CommandMode(%q) = %v, want %v", line, got, want)
		}
	}
}

// valuesOf returns the values of all tokens of one type.
func valuesOf(tokens []Token, tokenType TokenType) []string {
	var values []string
	for _, tok := range tokens {
		if tok.Type == tokenType {
			values = append(values, tok.Value)
		}
	}
	return values
}

func TestShowModeFindsValuesInText(t *testing.T) {
	tests := []struct {
		input string
		typ   TokenType
		want  []string
	}{
		{"peers 10.0.0.1, 10.0.0.2: (10.0.0.3), [10.0.0.4].", TokenIPv4, []string{"10.0.0.1", "10.0.0.2", "10.0.0.3", "10.0.0.4"}},
		{"Peer: 10.0.0.1+179 Local: 10.0.0.2+5000,", TokenIPv4, []string{"10.0.0.1", "10.0.0.2"}},
		{"peer didn't respond 10.0.0.1 isn't up", TokenIPv4, []string{"10.0.0.1"}},
		{"10.0.0.1's peer isn't 10.0.0.2", TokenIPv4, []string{"10.0.0.1", "10.0.0.2"}},
		{"error #5 from 10.0.0.1", TokenIPv4, []string{"10.0.0.1"}},
		{"a < 10.0.0.1 or <10.0.0.2>", TokenIPv4, []string{"10.0.0.1", "10.0.0.2"}},
		{"open \"quote 10.0.0.1\nnext \"line\"", TokenIPv4, []string{"10.0.0.1"}},
		{"999.0.0.1 10.0.0.1.5 10.0.0.1/33", TokenIPv4, nil},
		{"via fe80::1%ge-0/0/0.0 or 2001:db8::, ::ffff:10.0.0.1", TokenIPv6, []string{"fe80::1", "2001:db8::", "::ffff:10.0.0.1"}},
		{"Dead: 12:30:45 3d12:30 added: 1:2", TokenIPv6, nil},
		{"(10.0.0.0/24), 2001:db8::/32.", TokenIPv4Prefix, []string{"10.0.0.0/24"}},
		{"(10.0.0.0/24), 2001:db8::/32.", TokenIPv6Prefix, []string{"2001:db8::/32"}},
		{"on ge-0/0/0, (ae0.100) and gr-0/0/0: lt-0/0/0.1", TokenInterface, []string{"ge-0/0/0", "ae0.100", "gr-0/0/0", "lt-0/0/0.1"}},
		{"let me clear all of the ip, st, pe, em and pe1", TokenInterface, nil},
		{"vtep.32769 vlan100 irb fxp0.0 vme pfe-0/0/0 et-0/0/1:3.5", TokenInterface, []string{"vtep.32769", "vlan100", "irb", "fxp0.0", "vme", "pfe-0/0/0", "et-0/0/1:3.5"}},
		{"*[IS-IS/15] [BGP/170/-101], [Access-internal/12] [edit/x]", TokenRouteProtocol, []string{"[IS-IS/15]", "[BGP/170/-101]", "[Access-internal/12]"}},
		{"CUST.inet.0: bgp.l3vpn.0 bgp.evpn.0 inet.3, foo.0", TokenTableName, []string{"CUST.inet.0:", "bgp.l3vpn.0", "bgp.evpn.0", "inet.3"}},
		{"65001:10 65001:100", TokenCommunity, []string{"65001:10", "65001:100"}},
		{"5:30 12:30:45, 3d12:30 1w2d", TokenTimeDuration, []string{"5:30", "12:30:45", "3d12:30", "1w2d"}},
		{"(25 active, link down, Idle.", TokenStateBad, []string{"down", "Idle"}},
		{"user 'root' via \"ssh\"", TokenString, []string{"'root'", "\"ssh\""}},
		{"( [ < ' \" + % , ):", TokenIPv4, nil},
		{"# comment 10.0.0.1", TokenComment, []string{"# comment 10.0.0.1"}},
	}
	for _, tt := range tests {
		lex := New(tt.input)
		lex.SetParseMode(ParseModeShow)
		tokens := lex.Tokenize()
		if got := valuesOf(tokens, tt.typ); !slices.Equal(got, tt.want) {
			t.Errorf("%q: %v tokens = %q, want %q", tt.input, tt.typ, got, tt.want)
		}

		var text strings.Builder
		for _, tok := range tokens {
			text.WriteString(tok.Value)
		}
		if text.String() != tt.input {
			t.Errorf("tokens of %q spell %q", tt.input, text.String())
		}
	}
}

func TestPromptUserWithDot(t *testing.T) {
	const prompt = "first.last@r1> show version"
	if !IsPrompt(prompt) || CommandMode(prompt) != ParseModeShow {
		t.Errorf("%q is not seen as a prompt with a show command", prompt)
	}
}
