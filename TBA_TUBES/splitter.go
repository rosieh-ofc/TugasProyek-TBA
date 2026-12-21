package main

func Split(src string) []string {
	var out []string
	var buf []rune

	flush := func() {
		if len(buf) > 0 {
			out = append(out, string(buf))
			buf = buf[:0]
		}
	}

	for _, c := range src {
		switch c {
		case ' ', '\t', '\n', '\r':
			flush()
		case '=', '+', '-', '*', '/', '(', ')', ';':
			flush()
			out = append(out, string(c))
		default:
			buf = append(buf, c)
		}
	}
	flush()
	return out
}
