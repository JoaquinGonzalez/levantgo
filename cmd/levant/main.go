package main

import (
	"fmt"
	"os"
)

var s *Scanner
var p *Parser

func main() {
	var err error
	var f *os.File

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: invalid usage\n")
		fmt.Fprintf(os.Stderr, "levant <file>\n")
		os.Exit(1)
	}
	filename := os.Args[1]
	if f, err = os.Open(filename); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	if s, err = NewScanner(f); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	p = NewParser(s)
	block, err := p.Parse()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	//output(NewGenI386(), block)
	g := NewGenI386()
	code, err := g.gen(block)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Print(code)
}
