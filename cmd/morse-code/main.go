package main

import (
	"flag"
	"fmt"
	"os"

	"desafio-codigo-morse/internal/morse"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Uso: morse-code \"<mensagem em código Morse>\"\n")
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	input := flag.Arg(0)
	result := morse.ToText(input)
	fmt.Println(result)
}
