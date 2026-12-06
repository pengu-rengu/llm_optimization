package main

type Line interface {
	Eval()
}

type Expr interface {
	Eval()
}

type DeclareVar struct {
	name  string
	value Expr
}

func (declareVar DeclareVar) Eval() {
}

func parse_line(line string) Line {
	line_trimmed := strings.TrimSpace(line)
	parts, _ := parse_parts(line_trimmed)

	switch parts[0] {
	case "var":
		expr := parse_num(parts[2])
		return DeclareVar{name: parts[1], value: expr}
	}

	return DeclareVar{name: "sdf", value: FloatExpr{value: 12.0}}
}
