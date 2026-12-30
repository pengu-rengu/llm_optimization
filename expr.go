package main

type Expr interface {
	Eval(vars *map[string]Expr) Expr
}

type FloatExpr struct {
	value float64
}

func (expr FloatExpr) Eval(vars *map[string]Expr) Expr {
	return expr
}

type IntExpr struct {
	value int
}

func (expr IntExpr) Eval(vars *map[string]Expr) Expr {
	return expr
}

type BoolExpr struct {
	value bool
}

func (expr BoolExpr) Eval(vars *map[string]Expr) Expr {
	return expr
}

type VarExpr struct {
	identifier string
}

func (expr VarExpr) Eval(vars *map[string]Expr) Expr {
	return (*vars)[expr.identifier].Eval(vars)
}
