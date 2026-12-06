package main

import (
	"fmt"
)

func main() {
	s := "12.2f"
	fmt.Println(s)
	expr := parse_num(s)
	expr.Eval()
}
