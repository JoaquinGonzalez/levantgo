package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

func main() {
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
		p := params[0]
		switch p.(type) {
		case string:
			return int64(len(p.(string))), nil
		default:
			return int64(len(p.([]interface{}))), nil
		}
	}
	globalFn["concat"] = func(params []interface{}, b *Block) (interface{}, error) {
		sb := strings.Builder{}
		for _, p := range params {
			switch p.(type) {
			case string:
				sb.WriteString(p.(string))
			default:
				return nil, fmt.Errorf("Error: can only concat strings")
			}
		}
		return sb.String(), nil
	}
	globalFn["input"] = func(params []interface{}, b *Block) (interface{}, error) {
		if len(params) > 0 {
			switch params[0].(type) {
			case string:
				fmt.Print(params[0].(string))
			}
		}
		r := bufio.NewReader(os.Stdin)
		input, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		return input[:len(input)-1], nil
	}
	_, err = eval(block)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
