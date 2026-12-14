package domain

type Operation struct {
	A  int    `json:"a"`
	Op string `json:"op"`
	B  int    `json:"b"`
}

type CalculatorService interface {
	Calc(a int, op string, b int) (int, error)
}
