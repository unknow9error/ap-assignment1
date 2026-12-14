package service

import "fmt"

type CalculatorService struct{}

func NewCalculatorService() *CalculatorService {
	return &CalculatorService{}
}

func (s *CalculatorService) Calc(a int, op string, b int) (int, error) {
	return Calc(a, op, b)
}

func Calc(a int, op string, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			result = 0
			err = fmt.Errorf("calc %d %s %d: %v", a, op, b, r)
		}
	}()

	switch op {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		result = a / b
	case "%":
		result = a % b
	case "^":
		if b < 0 {
			panic("negative exponent")
		}
		result = 1
		for i := 0; i < b; i++ {
			result *= a
		}
	default:
		panic(fmt.Sprintf("unknown operator %q", op))
	}

	return result, nil
}
