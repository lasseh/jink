package highlighter

import (
	"strconv"
	"strings"
)

// SGR attributes that keep one bit each in remoteStyle.attrs. The numbers are
// the SGR codes that turn them on; 1-9 are bold to strikethrough.
const (
	sgrLastAttr   = 9
	sgrForeground = 38
	sgrBackground = 48
)

// remoteStyle tracks whether the program on the other end styles its own
// output. Highlighting such text would end its style at the first colored word.
type remoteStyle struct {
	attrs     uint64 // SGR attributes that are on, by code
	altScreen bool   // a full-screen program is running
}

// active reports whether text now belongs to the remote program's own styling.
func (r *remoteStyle) active() bool {
	return r.attrs != 0 || r.altScreen
}

// update follows one complete escape sequence.
func (r *remoteStyle) update(sequence string) {
	switch sequence {
	case "\x1b[?1049h", "\x1b[?1047h", "\x1b[?47h":
		r.altScreen = true
	case "\x1b[?1049l", "\x1b[?1047l", "\x1b[?47l":
		r.altScreen = false
	case "\x1bc", "\x1b[!p": // full and soft terminal reset
		*r = remoteStyle{}
	default:
		params, isCSI := strings.CutPrefix(sequence, "\x1b[")
		params, isSGR := strings.CutSuffix(params, "m")
		if isCSI && isSGR && strings.Trim(params, "0123456789;:") == "" {
			r.applySGR(strings.Split(params, ";"))
		}
	}
}

func (r *remoteStyle) applySGR(params []string) {
	for i := 0; i < len(params); i++ {
		param, _, hasSubparams := strings.Cut(params[i], ":")
		code, _ := strconv.Atoi(param) // an empty parameter means 0

		switch {
		case code == 0:
			r.attrs = 0
		case code <= sgrLastAttr:
			r.attrs |= 1 << code
		case code == 22: // neither bold nor faint
			r.attrs &^= 1<<1 | 1<<2
		case code == 25: // neither slow nor fast blink
			r.attrs &^= 1<<5 | 1<<6
		case code >= 23 && code <= 29:
			r.attrs &^= 1 << (code - 20)
		case code == 39:
			r.attrs &^= 1 << sgrForeground
		case code == 49:
			r.attrs &^= 1 << sgrBackground
		case code >= 30 && code <= 38, code >= 90 && code <= 97:
			r.attrs |= 1 << sgrForeground
		case code >= 40 && code <= 48, code >= 100 && code <= 107:
			r.attrs |= 1 << sgrBackground
		}

		// 38;5;n and 38;2;r;g;b carry the color in the parameters that follow.
		if (code == sgrForeground || code == sgrBackground) && !hasSubparams && i+1 < len(params) {
			switch params[i+1] {
			case "5":
				i += 2
			case "2":
				i += 4
			}
		}
	}
}
