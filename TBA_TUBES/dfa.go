package main

type Token string

const (
	VAR      Token = "VAR"
	INT_LIT  Token = "INT_LIT"
	ASSIGN   Token = "ASSIGN"
	ARITH_OP Token = "ARITH_OP"
	LPAREN   Token = "LPAREN"
	RPAREN   Token = "RPAREN"
	SEMI     Token = "SEMI"
)

func isLetter(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c rune) bool {
	return c >= '0' && c <= '9'
}

func dfaVariable(s string) (Token, bool) {
	state := 0
	for _, c := range s {
		switch {
		case state == 0 && (isLetter(c) || c == '_'):
			state = 1
		case state == 1 && (isLetter(c) || isDigit(c) || c == '_'):
			state = 1
		default:
			return "", false
		}
	}
	return VAR, state == 1
}

func dfaInteger(s string) (Token, bool) {
	state := 0
	for _, c := range s {
		if !isDigit(c) {
			return "", false
		}
		state = 1
	}
	return INT_LIT, state == 1
}

func dfaAssignOp(s string) (Token, bool) {
	state := 0
	for _, c := range s {
		if state != 0 || c != '=' {
			return "", false
		}
		state = 1
	}
	return ASSIGN, state == 1
}

func dfaArithOp(s string) (Token, bool) {
	state := 0
	for _, c := range s {
		if state != 0 || (c != '+' && c != '-' && c != '*' && c != '/') {
			return "", false
		}
		state = 1
	}
	return ARITH_OP, state == 1
}

func dfaDelimiter(s string) (Token, bool) {
	state := 0
	var tok Token
	for _, c := range s {
		if state != 0 {
			return "", false
		}
		switch c {
		case '(':
			tok = LPAREN
		case ')':
			tok = RPAREN
		case ';':
			tok = SEMI
		default:
			return "", false
		}
		state = 1
	}
	return tok, state == 1
}

var dfas = []func(string) (Token, bool){
	dfaVariable,
	dfaInteger,
	dfaAssignOp,
	dfaArithOp,
	dfaDelimiter,
}

func classify(lex string) (Token, bool) {
	for _, dfa := range dfas {
		if tok, ok := dfa(lex); ok {
			return tok, true
		}
	}
	return "", false
}

func Tokenize(lexemes []string) ([]Token, bool) {
	tokens := make([]Token, 0, len(lexemes))
	for _, lex := range lexemes {
		tok, ok := classify(lex)
		if !ok {
			return nil, false
		}
		tokens = append(tokens, tok)
	}
	return tokens, true
}
