package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Pemakaian: go run . path/to/input.cpp")
		os.Exit(1)
	}

	src, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal membaca file:", err)
		os.Exit(1)
	}

	tokens, ok := Tokenize(Split(string(src)))
	if !ok {
		fmt.Println("Syntax Error")
		return
	}

	names := make([]string, len(tokens))
	for i, t := range tokens {
		names[i] = string(t)
	}
	fmt.Println("[" + strings.Join(names, ", ") + "]")
}
