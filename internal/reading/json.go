package reading

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Parse reads the fixed feed response.
func Parse(b []byte) (Reading, error) {
	p := jp{b: b}
	p.ws()
	var r Reading
	if err := p.obj(&r); err != nil {
		return r, err
	}
	p.ws()
	if p.i != len(p.b) {
		return r, fmt.Errorf("feed: bad response")
	}
	return r, nil
}

// JSON renders the reading as the documented two-space JSON object.
func (r Reading) JSON() []byte {
	var b strings.Builder
	b.WriteString("{\n  \"occupancy\": ")
	if r.Occupancy {
		b.WriteString("true")
	} else {
		b.WriteString("false")
	}
	b.WriteString(",\n  \"people\": ")
	b.WriteString(strconv.Itoa(r.People))
	b.WriteString(",\n  \"last_activity\": ")
	b.WriteString(q(r.LastActivity))
	b.WriteString(",\n  \"noise_level\": ")
	b.WriteString(strconv.Itoa(r.NoiseLevel))
	b.WriteString(",\n  \"updated\": ")
	b.WriteString(q(r.Updated))
	b.WriteString(",\n  \"history\": ")
	if r.History == nil {
		b.WriteString("null")
	} else {
		b.WriteString("[\n")
		for i, s := range r.History {
			if i > 0 {
				b.WriteString(",\n")
			}
			b.WriteString("    {\n      \"t\": ")
			b.WriteString(q(s.T))
			b.WriteString(",\n      \"count\": ")
			b.WriteString(strconv.Itoa(s.Count))
			b.WriteString("\n    }")
		}
		b.WriteString("\n  ]")
	}
	b.WriteString("\n}")
	return []byte(b.String())
}

// JSONLine renders the reading as one compact JSON object for streaming.
func (r Reading) JSONLine() []byte {
	var b strings.Builder
	b.WriteString(`{"occupancy":`)
	b.WriteString(strconv.FormatBool(r.Occupancy))
	b.WriteString(`,"people":`)
	b.WriteString(strconv.Itoa(r.People))
	b.WriteString(`,"last_activity":`)
	b.WriteString(q(r.LastActivity))
	b.WriteString(`,"noise_level":`)
	b.WriteString(strconv.Itoa(r.NoiseLevel))
	b.WriteString(`,"updated":`)
	b.WriteString(q(r.Updated))
	b.WriteString(`,"history":`)
	if r.History == nil {
		b.WriteString("null")
	} else {
		b.WriteString("[")
		for i, s := range r.History {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(`{"t":`)
			b.WriteString(q(s.T))
			b.WriteString(`,"count":`)
			b.WriteString(strconv.Itoa(s.Count))
			b.WriteString("}")
		}
		b.WriteString("]")
	}
	b.WriteString("}")
	return []byte(b.String())
}

type jp struct {
	b []byte
	i int
}

func (p *jp) ws() {
	for p.i < len(p.b) {
		switch p.b[p.i] {
		case ' ', '\n', '\r', '\t':
			p.i++
		default:
			return
		}
	}
}

func (p *jp) eat(c byte) bool {
	p.ws()
	if p.i < len(p.b) && p.b[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *jp) need(c byte) error {
	if !p.eat(c) {
		return fmt.Errorf("feed: bad response")
	}
	return nil
}

func (p *jp) str() (string, error) {
	if err := p.need('"'); err != nil {
		return "", err
	}
	var b strings.Builder
	for p.i < len(p.b) {
		c := p.b[p.i]
		p.i++
		switch c {
		case '"':
			return b.String(), nil
		case '\\':
			if p.i >= len(p.b) {
				return "", fmt.Errorf("feed: bad response")
			}
			e := p.b[p.i]
			p.i++
			switch e {
			case '"', '\\', '/':
				b.WriteByte(e)
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'u':
				r, err := p.hex4()
				if err != nil {
					return "", err
				}
				if utf16.IsSurrogate(r) {
					if p.i+1 < len(p.b) && p.b[p.i] == '\\' && p.b[p.i+1] == 'u' {
						p.i += 2
						r2, err := p.hex4()
						if err != nil {
							return "", err
						}
						if d := utf16.DecodeRune(r, r2); d != utf8.RuneError {
							r = d
						}
					}
				}
				b.WriteRune(r)
			default:
				return "", fmt.Errorf("feed: bad response")
			}
		default:
			b.WriteByte(c)
		}
	}
	return "", fmt.Errorf("feed: bad response")
}

func (p *jp) hex4() (rune, error) {
	if p.i+4 > len(p.b) {
		return 0, fmt.Errorf("feed: bad response")
	}
	var r rune
	for k := 0; k < 4; k++ {
		c := p.b[p.i+k]
		var v byte
		switch {
		case c >= '0' && c <= '9':
			v = c - '0'
		case c >= 'a' && c <= 'f':
			v = c - 'a' + 10
		case c >= 'A' && c <= 'F':
			v = c - 'A' + 10
		default:
			return 0, fmt.Errorf("feed: bad response")
		}
		r = r<<4 | rune(v)
	}
	p.i += 4
	return r, nil
}

func (p *jp) num() (int, error) {
	p.ws()
	start := p.i
	if p.i < len(p.b) && p.b[p.i] == '-' {
		p.i++
	}
	for p.i < len(p.b) && p.b[p.i] >= '0' && p.b[p.i] <= '9' {
		p.i++
	}
	if start == p.i || (p.i == start+1 && p.b[start] == '-') {
		return 0, fmt.Errorf("feed: bad response")
	}
	n, err := strconv.Atoi(string(p.b[start:p.i]))
	if err != nil {
		return 0, fmt.Errorf("feed: bad response")
	}
	return n, nil
}

func (p *jp) boolean() (bool, error) {
	p.ws()
	if p.i+4 <= len(p.b) && string(p.b[p.i:p.i+4]) == "true" {
		p.i += 4
		return true, nil
	}
	if p.i+5 <= len(p.b) && string(p.b[p.i:p.i+5]) == "false" {
		p.i += 5
		return false, nil
	}
	return false, fmt.Errorf("feed: bad response")
}

func (p *jp) null() bool {
	p.ws()
	if p.i+4 <= len(p.b) && string(p.b[p.i:p.i+4]) == "null" {
		p.i += 4
		return true
	}
	return false
}

func (p *jp) obj(r *Reading) error {
	if err := p.need('{'); err != nil {
		return err
	}
	p.ws()
	if p.eat('}') {
		return nil
	}
	for {
		key, err := p.str()
		if err != nil {
			return err
		}
		if err := p.need(':'); err != nil {
			return err
		}
		switch key {
		case "occupancy":
			v, err := p.boolean()
			if err != nil {
				return err
			}
			r.Occupancy = v
		case "people":
			v, err := p.num()
			if err != nil {
				return err
			}
			r.People = v
		case "last_activity":
			v, err := p.str()
			if err != nil {
				return err
			}
			r.LastActivity = v
		case "noise_level":
			v, err := p.num()
			if err != nil {
				return err
			}
			r.NoiseLevel = v
		case "updated":
			v, err := p.str()
			if err != nil {
				return err
			}
			r.Updated = v
		case "history":
			if err := p.history(r); err != nil {
				return err
			}
		default:
			if err := p.skip(); err != nil {
				return err
			}
		}
		if p.eat(',') {
			continue
		}
		if p.eat('}') {
			return nil
		}
		return fmt.Errorf("feed: bad response")
	}
}

func (p *jp) history(r *Reading) error {
	if p.null() {
		r.History = nil
		return nil
	}
	if !p.eat('[') {
		return fmt.Errorf("feed: bad response")
	}
	r.History = []Sample{}
	if p.eat(']') {
		return nil
	}
	for {
		if err := p.sample(r); err != nil {
			return err
		}
		if p.eat(',') {
			continue
		}
		if p.eat(']') {
			return nil
		}
		return fmt.Errorf("feed: bad response")
	}
}

func (p *jp) sample(r *Reading) error {
	if err := p.need('{'); err != nil {
		return err
	}
	var s Sample
	p.ws()
	if p.eat('}') {
		r.History = append(r.History, s)
		return nil
	}
	for {
		key, err := p.str()
		if err != nil {
			return err
		}
		if err := p.need(':'); err != nil {
			return err
		}
		switch key {
		case "t":
			s.T, err = p.str()
			if err != nil {
				return err
			}
		case "count":
			s.Count, err = p.num()
			if err != nil {
				return err
			}
		default:
			if err := p.skip(); err != nil {
				return err
			}
		}
		if p.eat(',') {
			continue
		}
		if p.eat('}') {
			r.History = append(r.History, s)
			return nil
		}
		return fmt.Errorf("feed: bad response")
	}
}

func (p *jp) skip() error {
	p.ws()
	if p.i >= len(p.b) {
		return fmt.Errorf("feed: bad response")
	}
	switch p.b[p.i] {
	case '"':
		_, err := p.str()
		return err
	case '{':
		if err := p.need('{'); err != nil {
			return err
		}
		p.ws()
		if p.eat('}') {
			return nil
		}
		for {
			if _, err := p.str(); err != nil {
				return err
			}
			if err := p.need(':'); err != nil {
				return err
			}
			if err := p.skip(); err != nil {
				return err
			}
			if p.eat(',') {
				continue
			}
			if p.eat('}') {
				return nil
			}
			return fmt.Errorf("feed: bad response")
		}
	case '[':
		if err := p.need('['); err != nil {
			return err
		}
		p.ws()
		if p.eat(']') {
			return nil
		}
		for {
			if err := p.skip(); err != nil {
				return err
			}
			if p.eat(',') {
				continue
			}
			if p.eat(']') {
				return nil
			}
			return fmt.Errorf("feed: bad response")
		}
	case 't', 'f':
		_, err := p.boolean()
		return err
	case 'n':
		if p.null() {
			return nil
		}
		return fmt.Errorf("feed: bad response")
	default:
		_, err := p.num()
		return err
	}
}

func q(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); {
		c := s[i]
		switch c {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
			i++
		case '\n':
			b.WriteString(`\n`)
			i++
		case '\r':
			b.WriteString(`\r`)
			i++
		case '\t':
			b.WriteString(`\t`)
			i++
		case '\b':
			b.WriteString(`\b`)
			i++
		case '\f':
			b.WriteString(`\f`)
			i++
		default:
			if c < 0x20 {
				const h = "0123456789abcdef"
				b.WriteString(`\u00`)
				b.WriteByte(h[c>>4])
				b.WriteByte(h[c&15])
				i++
				continue
			}
			if c < utf8.RuneSelf {
				b.WriteByte(c)
				i++
				continue
			}
			r, size := utf8.DecodeRuneInString(s[i:])
			if r == utf8.RuneError && size == 1 {
				b.WriteString(`\ufffd`)
				i++
			} else {
				b.WriteString(s[i : i+size])
				i += size
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
