package main

import "fmt"

func parse_parts(line_str string) ([]string, []bool) {
	var parts []string
	var part []rune
	var nested []bool

	paren_count := 0
	for _, r := range line_str {
		fmt.Println(string(r))
		fmt.Println("-------")
		if paren_count == 1 && (r == ' ' || r == ')') {
			is_nested := len(part) > 0 && part[0] == '('
			nested = append(nested, is_nested)

			part_str := string(part)
			parts = append(parts, part_str)
			part = nil
		} else if r == '(' {
			paren_count++
			if paren_count > 1 {
				part = append(part, r)
			}
		} else if r == ')' {
			if paren_count > 1 {
				part = append(part, r)
			}
			paren_count--
		} else {
			part = append(part, r)
		}
	}

	return parts, nested
}
