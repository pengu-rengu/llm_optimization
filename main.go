package main

import (
	"fmt"
	"strings"
)

func main() {
	s := `
(var asdf (+ 1 0))
(var sdfdfd (* 12 2 (+ 3 3)))
`

	for line_str := range strings.SplitSeq(s, "\n") {
		line_trimmed := strings.TrimSpace(line_str)
		if len(line_trimmed) == 0 {
			continue
		}
		line := parse_line(line_trimmed)
		fmt.Println(line)
	}
}
