package main

import (
	//"bufio"
	"fmt"
	"io"
	"math"
	"os"
)

func main() {
	/*
	r := bufio.NewReader(os.Stdin)
	for  {
		input, err := r.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error\n")
			os.Exit(1)
		}
		tokens, err := lex(input)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			continue
		}
		currentExpr = nil
		expr, err := parse(tokens)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			continue
		}
		res, err := eval(expr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			continue
		}
		fmt.Printf("%v\n", res)
	}
	*/
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: invalid usage\n")
		fmt.Fprintf(os.Stderr, "gocalc <expr>\n")
		os.Exit(1)
	}
	filename := os.Args[1]
	f, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid filename")
		os.Exit(1)
	}
	fcontent, err := io.ReadAll(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: cannot read file")
		os.Exit(1)
	}
	input := string(fcontent)
	tokens, err := lex(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	block, err := parse(tokens.root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	globalFn["pow"] = func(params []interface{}, b *Block) (interface{}, error) {
		if len(params) != 2 {
			return nil, fmt.Errorf("Error: invalid function parameters")
		}
		return math.Pow(params[0].(float64), params[1].(float64)), nil
	}
	globalFn["print"] = func(params []interface{}, b *Block) (interface{}, error) {
		if len(params) != 1 {
			return nil, fmt.Errorf("Error: invalid function paramenters")
		}
		fmt.Printf("%v\n", params[0])
		return nil, nil
	}
	globalFn["len"] = func(params []interface{}, b *Block) (interface{}, error) {
		if len(params) > 1 {
			return nil, fmt.Errorf("Error: invalid param length")
		}
		arrayParams := params[0].([]interface{})
		return int64(len(arrayParams)), nil
	}
	_, err = eval(block)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
