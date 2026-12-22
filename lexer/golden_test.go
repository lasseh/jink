package lexer

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files")

// The golden files freeze token output, because other programs import the lexer
// and act on the tokens: some lex syslog messages in show mode, others render
// configuration in config mode or mixed snippets in auto mode. A change to a
// golden file is a change for them.

// showModeCorpus holds the syslog messages and show output importers lex.
var showModeCorpus = []string{
	"BGP peer 10.0.0.1 (External AS 65001) changed state from Established to Idle",
	"bgp_recv: peer 2001:db8::1 (Internal AS 64512) received unexpected EOF",
	"RPD_BGP_NEIGHBOR_STATE_CHANGED: BGP peer 192.0.2.1 (External AS 65002) changed state from OpenConfirm to Established (event RecvKeepAlive)",
	"SNMP_TRAP_LINK_DOWN: ifIndex 526, ifAdminStatus up(1), ifOperStatus down(2), ifName ge-0/0/1",
	"mib2d: SNMP_TRAP_LINK_UP: ifIndex 601, ifName xe-0/1/0.100",
	"Interface ae0 flapped 12 times in 5m",
	"ospf neighbor 172.16.0.2 (realm ospf-v2 et-0/0/0.0 area 0.0.0.0) state changed from Full to Down",
	"route 10.1.0.0/16 via 192.0.2.254 [BGP/170] 1w2d 03:04:05 AS path: 65001 I",
	"prefix 2001:db8:1::/48 community 65001:100 from inet6.0",
	"inet.0: 912345 destinations, 1824690 routes (912345 active, 0 holddown, 0 hidden)",
	"MAC 00:11:22:33:44:55 moved from ge-0/0/1.0 to ge-0/0/2.0 on vlan-id 100",
	"CPU usage 95% memory 12.5GB of 16GB",
	"chassisd: FPC 0 temperature 85 degrees, status Warning",
	"session opened for user \"admin\" by (uid=0)",
	"login failed for 'root' from 198.51.100.7 port 22",
	"Peer                     AS      InPkt     OutPkt    OutQ   Flaps Last Up/Dwn State",
	"10.0.0.1              65001       1234       1235       0       0    1:02:03 Establ",
	"ge-0/0/0                up    up   inet     192.168.1.1/24",
	"user@router>",
	"user@router> ",
	"user@router>\n",
	"user@router> show bgp summary",
	"user@router> show route ",
	"admin@edge-1.example.net# set system host-name edge-1",
	"[edit interfaces]\nuser@router#",
	"{master:0}[edit]user@router# commit check",
	"\ruser@router> show chassis alarms\n",
	"+ set system host-name new",
	"- set system host-name old",
	"[edit system]",
	"# comment line with 10.0.0.1",
	"/* block */ peer 10.0.0.2 Active",
	"description \"link to core\"; unit 0",
	"policy-statement EXPORT { term 1 { then accept; } }",
	"Connect ExStart 2Way Init Loading",
	"",
	"   ",
	"\ttabbed 10.0.0.3\r\n",
	"multi\nline 10.0.0.4 down\nthird up",
	"BGP peer 10.0.0.1, 10.0.0.2: (10.0.0.3) [2001:db8::1] down",
	"Peer: 192.0.2.1+179 AS 65001 Local: 192.0.2.2+51234 AS 65002",
	"next hop fe80::1%ge-0/0/0.0 on ge-0/0/1, ge-0/0/2.100.",
	"peer didn't respond 10.0.0.1, the peer's last error #5 10.0.0.2",
	"value < 10.0.0.1 and <10.0.0.2> but interfaces <ge-*>",
	"unclosed \"quote 10.0.0.1",
	"clear all sessions, let me see the ip of st and pe",
	"ISIS 10.0.0.0/24 *[IS-IS/15] 3d12:30, metric 20 CUST.inet.0: bgp.l3vpn.0",
	"RT 65001:10 up 5:30 Dead: 35",
}

// configModeCorpus holds the configuration importers render.
var configModeCorpus = []string{
	"## Last commit: 2024-01-15 10:30:00 UTC by admin\nversion 21.4R3.5;\nsystem {\n    host-name core-1;\n    services {\n        ssh;\n        netconf {\n            ssh;\n        }\n    }\n}",
	"interfaces {\n    ge-0/0/0 {\n        description \"Uplink to ISP\";\n        unit 0 {\n            family inet {\n                address 203.0.113.1/30;\n            }\n            family inet6 {\n                address 2001:db8::1/64;\n            }\n        }\n    }\n}",
	"set interfaces xe-0/1/0:2.100 vlan-id 100",
	"set interfaces gr-0/0/0 unit 0 tunnel source 192.0.2.1",
	"set interfaces lt-0/0/0 unit 1 peer-unit 2",
	"set interfaces irb unit 100 family inet address 10.0.0.1/24",
	"set interfaces fxp0 unit 0 family inet address 192.0.2.10/24",
	"set interfaces vtep unit 32769",
	"set protocols lldp interface all",
	"set protocols ospf area 0.0.0.0 interface ae0.0 interface-type p2p",
	"set protocols bgp group ext neighbor 2001:db8::2 peer-as 65001",
	"set routing-options static route 0.0.0.0/0 next-hop 203.0.113.2",
	"set routing-options static route ::/0 next-hop fe80::1",
	"set policy-options community C members 65001:100",
	"set policy-options community T members target:65001:100",
	"set policy-options as-path A \"^65001 .*$\"",
	"set policy-options policy-statement P term 1 then local-preference 200",
	"set firewall family inet filter F term T from destination-port ssh",
	"set firewall family inet filter F term T then count drops",
	"set system name-server 192.0.2.53",
	"set system syslog host 10.0.0.100 any any",
	"set system root-authentication encrypted-password \"$6$abc#1\" ## SECRET-DATA",
	"set snmp community public authorization read-only",
	"set groups G interfaces <ge-*> unit <*> family inet mtu 1500",
	"set class-of-service interfaces ge-0/0/0 shaping-rate 100m",
	"set security ike proposal P authentication-method pre-shared-keys",
	"set vlans v100 vlan-id 100",
	"delete interfaces ge-0/0/1 disable",
	"deactivate protocols isis",
	"inactive: ge-0/0/2 {\n    unit 0;\n}",
	"/* core link */\nge-0/0/3 {\n    mtu 9192;\n}",
	"/* two\n   lines */\nge-0/0/4 {\n    unit 0;\n}",
	"members [ v100 v200 ];",
	"[edit interfaces]\n+   ge-0/0/5 {\n+       unit 0;\n+   }\n-   ge-0/0/6;",
	"route-distinguisher 10.0.0.1:100;",
	"static-mac 00:11:22:33:44:55;",
	"tell me all about it",
	"message \"line one\nline two\";",
}

// autoModeCorpus holds snippets whose mode the lexer has to detect.
var autoModeCorpus = []string{
	"set system host-name r1",
	"user@r1> show route",
	"[edit]\nuser@r1# set system host-name r2",
	"Peer                     AS      InPkt     OutPkt    OutQ   Flaps Last Up/Dwn State\n10.0.0.1              65001       1234       1235       0       0    1:02:03 Establ",
	"Interface               Admin Link Proto    Local                 Remote\nge-0/0/0                up    down",
	"inet.0: 25 destinations, 30 routes (25 active, 0 holddown, 0 hidden)\n\n0.0.0.0/0          *[Static/5] 2w3d 12:30:45\n                    > to 203.0.113.2 via ge-0/0/0.0",
	"Physical interface: ge-0/0/0, Enabled, Physical link is Down\n  Interface index: 148, SNMP ifIndex: 526",
}

func dumpTokens(b *strings.Builder, input string, mode ParseMode) {
	fmt.Fprintf(b, "INPUT %q\n", input)
	lex := New(input)
	if mode != ParseModeAuto {
		lex.SetParseMode(mode)
	}
	for _, tok := range lex.Tokenize() {
		fmt.Fprintf(b, "%d:%d %s %q\n", tok.Line, tok.Column, tok.Type, tok.Value)
	}
}

func TestGoldenTokens(t *testing.T) {
	tests := []struct {
		name   string
		mode   ParseMode
		corpus []string
	}{
		{"show_mode", ParseModeShow, showModeCorpus},
		{"config_mode", ParseModeConfig, configModeCorpus},
		{"auto_mode", ParseModeAuto, autoModeCorpus},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			for _, input := range tt.corpus {
				dumpTokens(&b, input, tt.mode)
			}
			compareGolden(t, "testdata/"+tt.name+".golden", b.String())
		})
	}
}

func compareGolden(t *testing.T, file, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got == string(want) {
		return
	}
	gotLines := strings.Split(got, "\n")
	wantLines := strings.Split(string(want), "\n")
	for i := 0; i < len(gotLines) && i < len(wantLines); i++ {
		if gotLines[i] != wantLines[i] {
			t.Fatalf("tokens changed at %s:%d:\n  got:  %s\n  want: %s", file, i+1, gotLines[i], wantLines[i])
		}
	}
	t.Fatalf("tokens changed in %s: got %d lines, want %d", file, len(gotLines), len(wantLines))
}
