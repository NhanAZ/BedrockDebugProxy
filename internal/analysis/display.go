package analysis

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

// DisplayFilter is an immutable predicate over one observation. It cannot read
// a blob or correlate a raw packet with an adjacent decode.
type DisplayFilter struct {
	field, op, text string
	number          uint64
	left, right     *DisplayFilter
}

var displayToken = regexp.MustCompile(`^([A-Za-z0-9_.]+|"(?:[^"\\]|\\.)*"|==|!=|<=|>=|&&|\|\||[()!<>])`)

type filterParser struct {
	tokens []string
	at     int
}

func ParseDisplayFilter(expr string) (*DisplayFilter, error) {
	if len(expr) > 4096 || !utf8.ValidString(expr) {
		return nil, errors.New("expected UTF-8 filter up to 4096 bytes")
	}
	var p filterParser
	for {
		rest := strings.TrimLeft(expr, " \t\r\n")
		if rest == "" {
			break
		}
		if len(p.tokens) >= 256 {
			return nil, errors.New("display filter exceeds 256 tokens")
		}
		token := displayToken.FindString(rest)
		if token == "" {
			return nil, fmt.Errorf("invalid syntax at token %d", len(p.tokens)+1)
		}
		p.tokens = append(p.tokens, token)
		expr = rest[len(token):]
	}
	result, err := p.expression(0)
	if err != nil {
		return nil, err
	}
	if p.at != len(p.tokens) {
		return nil, fmt.Errorf("expected logical operator at token %d", p.at+1)
	}
	return result, nil
}

func (p *filterParser) peek() string {
	if p.at == len(p.tokens) {
		return ""
	}
	return p.tokens[p.at]
}

func (p *filterParser) take() string {
	token := p.peek()
	if token != "" {
		p.at++
	}
	return token
}

// Precedence climbing keeps negation tighter than conjunction and disjunction.
func (p *filterParser) expression(minimum int) (*DisplayFilter, error) {
	token := p.take()
	var node *DisplayFilter
	var err error
	switch token {
	case "(":
		node, err = p.expression(0)
		if err == nil && p.take() != ")" {
			return nil, fmt.Errorf("expected closing parenthesis after token %d", p.at)
		}
	case "!", "not":
		node = &DisplayFilter{op: "not"}
		node.left, err = p.expression(3)
	case "sent", "received", "failed":
		node = &DisplayFilter{field: token}
	default:
		node, err = p.comparison(token)
	}
	if err != nil {
		return nil, err
	}
	for {
		var strength int
		switch p.peek() {
		case "and", "&&":
			strength = 2
		case "or", "||":
			strength = 1
		default:
			return node, nil
		}
		if strength < minimum {
			return node, nil
		}
		op := p.take()
		rhs, err := p.expression(strength + 1)
		if err != nil {
			return nil, err
		}
		node = &DisplayFilter{left: node, right: rhs, op: op}
	}
}

func (p *filterParser) comparison(field string) (*DisplayFilter, error) {
	node := &DisplayFilter{field: field}
	switch field {
	case "name", "kind", "status", "stage", "connection", "channel", "severity":
		node.op = p.take()
		if node.op != "==" && node.op != "!=" && node.op != "contains" {
			return nil, fmt.Errorf("%s needs ==, != or contains", field)
		}
		value := p.take()
		if !strings.HasPrefix(value, "\"") || json.Unmarshal([]byte(value), &node.text) != nil {
			return nil, fmt.Errorf("%s needs a double-quoted JSON string", field)
		}
	case "id", "frame.number", "frame.len", "unread", "hop":
		node.op = p.take()
		switch node.op {
		case "==", "!=", "<", "<=", ">", ">=":
		default:
			return nil, fmt.Errorf("%s needs a numeric comparison", field)
		}
		term, base := p.take(), 10
		if strings.HasPrefix(term, "0x") || strings.HasPrefix(term, "0X") {
			term, base = term[2:], 16
		}
		n, err := strconv.ParseUint(term, base, 64)
		if err != nil {
			return nil, fmt.Errorf("%s needs an unsigned decimal or hexadecimal integer", field)
		}
		node.number = n
	default:
		return nil, fmt.Errorf("expected field, flag or group at token %d", max(1, p.at))
	}
	return node, nil
}

func (f *DisplayFilter) Matches(e *capture.Event) bool {
	switch f.op {
	case "and", "&&":
		return f.left.Matches(e) && f.right.Matches(e)
	case "or", "||":
		return f.left.Matches(e) || f.right.Matches(e)
	case "not":
		return !f.left.Matches(e)
	}
	switch f.field {
	case "received":
		return e.Direction == capture.DirectionServerToClient
	case "sent":
		return e.Direction == capture.DirectionClientToServer
	case "failed":
		return e.Kind == "packet.decode_error" || e.Packet != nil && e.Packet.DecodeStatus == "decode_error"
	case "frame.number":
		return f.matchNumber(e.Sequence)
	case "frame.len":
		return e.Blob != nil && e.Blob.Size >= 0 && f.matchNumber(uint64(e.Blob.Size))
	case "hop":
		return e.Hop >= 0 && f.matchNumber(uint64(e.Hop))
	case "id":
		return e.Packet != nil && f.matchNumber(uint64(e.Packet.ID))
	case "unread":
		return e.Packet != nil && e.Packet.UnreadBytes >= 0 && f.matchNumber(uint64(e.Packet.UnreadBytes))
	case "name":
		return e.Packet != nil && f.matchText(e.Packet.Name)
	case "status":
		return e.Packet != nil && f.matchText(e.Packet.DecodeStatus)
	case "kind":
		return f.matchText(e.Kind)
	case "stage":
		return f.matchText(e.Stage)
	case "channel":
		return f.matchText(e.Channel)
	case "connection":
		return f.matchText(e.ConnectionID)
	case "severity":
		return f.matchText(string(e.Severity))
	}
	return false
}

func (f *DisplayFilter) matchText(s string) bool {
	if s == "" {
		return false
	}
	if f.op == "contains" {
		return strings.Contains(s, f.text)
	}
	return (s == f.text) == (f.op == "==")
}

func (f *DisplayFilter) matchNumber(n uint64) bool {
	switch f.op {
	case "==":
		return n == f.number
	case "!=":
		return n != f.number
	case ">":
		return n > f.number
	case ">=":
		return n >= f.number
	case "<":
		return n < f.number
	case "<=":
		return n <= f.number
	}
	return false
}
