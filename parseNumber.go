package hjson

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
)

type parseNumber struct {
	data []byte
	at   int  // The index of the current character
	ch   byte // The current character
}

func (p *parseNumber) next() bool {
	// get the next character.
	len := len(p.data)
	if p.at < len {
		p.ch = p.data[p.at]
		p.at++
		return true
	}
	if p.at == len {
		p.at++
		p.ch = 0
	}
	return false
}

func (p *parseNumber) peek(offs int) byte {
	pos := p.at + offs
	if pos >= 0 && pos < len(p.data) {
		return p.data[pos]
	}
	return 0
}

func startsWithNumber(text []byte) bool {
	// The json.Number path does not convert the text to a float64, so a
	// number that is out of the float64 range counts as a number here. Such
	// a string has to be quoted when it is written out, because it cannot
	// be read back into a float64.
	if _, err := tryParseNumber(text, true, true); err == nil {
		return true
	}
	return false
}

func tryParseNumber(text []byte, stopAtNext, useJSONNumber bool) (interface{}, error) {
	// Parse a number value.

	p := parseNumber{
		data: text,
		at:   0,
		ch:   ' ',
	}
	leadingZeros := 0
	testLeading := true
	p.next()
	if p.ch == '-' {
		p.next()
	}
	for p.ch >= '0' && p.ch <= '9' {
		if testLeading {
			if p.ch == '0' {
				leadingZeros++
			} else {
				testLeading = false
			}
		}
		p.next()
	}
	if testLeading {
		leadingZeros--
	} // single 0 is allowed
	if p.ch == '.' {
		p.next()
		// a fraction needs at least one digit
		if p.ch < '0' || p.ch > '9' {
			return 0, errors.New("Invalid number")
		}
		for p.ch >= '0' && p.ch <= '9' {
			p.next()
		}
	}
	if p.ch == 'e' || p.ch == 'E' {
		p.next()
		if p.ch == '-' || p.ch == '+' {
			p.next()
		}
		// an exponent needs at least one digit
		if p.ch < '0' || p.ch > '9' {
			return 0, errors.New("Invalid number")
		}
		for p.ch >= '0' && p.ch <= '9' {
			p.next()
		}
	}

	end := p.at

	// skip white/to (newline)
	for p.at <= len(p.data) && p.ch <= ' ' {
		p.next()
	}

	trailing := p.at <= len(p.data)
	if stopAtNext {
		// end scan if we find a punctuator character like ,}] or a comment
		if p.ch == ',' || p.ch == '}' || p.ch == ']' ||
			p.ch == '#' || p.ch == '/' && (p.peek(0) == '/' || p.peek(0) == '*') {
			trailing = false
		}
	}

	if trailing || leadingZeros != 0 {
		return 0, errors.New("Invalid number")
	}
	if useJSONNumber {
		return json.Number(string(p.data[0 : end-1])), nil
	}
	number, err := strconv.ParseFloat(string(p.data[0:end-1]), 64)
	if err != nil {
		return 0, err
	}
	if math.IsInf(number, 0) || math.IsNaN(number) {
		return 0, errors.New("Invalid number")
	}
	return number, nil
}
