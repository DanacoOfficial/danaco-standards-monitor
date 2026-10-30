// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package spdx

import (
	"errors"
	"regexp"
	"strings"
)

var identRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-]*\+?$`)

type parser struct {
	tokens []string
	pos    int
}

// Parse validates an SPDX license expression per SPDX Specification 2.3 § 10.
// Returns the set of license identifiers used (without `+` or exception).
func Parse(expression string) ([]string, error) {
	tokens, err := tokenize(expression)
	if err != nil {
		return nil, err
	}
	if len(tokens) == 0 {
		return nil, errors.New("spdx: puste wyrażenie")
	}
	p := &parser{tokens: tokens}
	ids, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.tokens) {
		return nil, errors.New("spdx: nadmiarowy token `" + p.tokens[p.pos] + "`")
	}
	return ids, nil
}

func tokenize(expression string) ([]string, error) {
	expression = strings.TrimSpace(expression)
	var tokens []string
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			tokens = append(tokens, buf.String())
			buf.Reset()
		}
	}
	for _, r := range expression {
		switch r {
		case ' ', '\t':
			flush()
		case '(', ')':
			flush()
			tokens = append(tokens, string(r))
		default:
			buf.WriteRune(r)
		}
	}
	flush()
	return tokens, nil
}

func (p *parser) peek() string {
	if p.pos >= len(p.tokens) {
		return ""
	}
	return p.tokens[p.pos]
}

func (p *parser) consume() string {
	t := p.peek()
	p.pos++
	return t
}

func (p *parser) parseExpression() ([]string, error) {
	ids, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for {
		next := p.peek()
		if next != "AND" && next != "OR" {
			break
		}
		p.consume()
		more, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		ids = append(ids, more...)
	}
	return ids, nil
}

func (p *parser) parseTerm() ([]string, error) {
	ids, err := p.parseFactor()
	if err != nil {
		return nil, err
	}
	if p.peek() == "WITH" {
		p.consume()
		if p.pos >= len(p.tokens) {
			return nil, errors.New("spdx: brak identyfikatora po `WITH`")
		}
		exception := p.consume()
		if !identRe.MatchString(exception) {
			return nil, errors.New("spdx: identyfikator wyjątku `" + exception + "` ma nieprawidłową formę")
		}
	}
	return ids, nil
}

func (p *parser) parseFactor() ([]string, error) {
	if p.peek() == "(" {
		p.consume()
		ids, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if p.peek() != ")" {
			return nil, errors.New("spdx: brak zamykającego nawiasu")
		}
		p.consume()
		return ids, nil
	}
	if p.pos >= len(p.tokens) {
		return nil, errors.New("spdx: oczekiwany identyfikator")
	}
	token := p.consume()
	if token == "AND" || token == "OR" || token == "WITH" {
		return nil, errors.New("spdx: słowo kluczowe `" + token + "` w miejscu identyfikatora")
	}
	if !identRe.MatchString(token) {
		return nil, errors.New("spdx: identyfikator `" + token + "` ma nieprawidłową formę")
	}
	return []string{strings.TrimSuffix(token, "+")}, nil
}
