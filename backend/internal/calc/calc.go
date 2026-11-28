// Package calc contiene la lógica aritmética pura. No sabe nada de HTTP.
package calc

import (
	"errors"
	"math"
)

type Operation string

const (
	Add        Operation = "add"
	Subtract   Operation = "subtract"
	Multiply   Operation = "multiply"
	Divide     Operation = "divide"
	Power      Operation = "power"
	Sqrt       Operation = "sqrt"       // unaria: solo usa a
	Percentage Operation = "percentage" // a percent of b => a/100*b
)

var (
	ErrInvalidOperation = errors.New("operación desconocida")
	ErrMissingOperand   = errors.New("el operando 'b' es obligatorio para esta operación")
	ErrDivisionByZero   = errors.New("no se puede dividir entre cero")
	ErrNegativeSqrt     = errors.New("no existe la raíz cuadrada de un número negativo")
	ErrNotFinite        = errors.New("el resultado no es un número finito")
)

// Calculate aplica op sobre a (y sobre b en las operaciones binarias).
// b es un puntero para distinguir "no enviado" de 0.
func Calculate(op Operation, a float64, b *float64) (float64, error) {
	var r float64

	if op == Sqrt {
		if a < 0 {
			return 0, ErrNegativeSqrt
		}
		r = math.Sqrt(a)
	} else {
		switch op {
		case Add, Subtract, Multiply, Divide, Power, Percentage:
		default:
			return 0, ErrInvalidOperation
		}
		if b == nil {
			return 0, ErrMissingOperand
		}
		switch op {
		case Add:
			r = a + *b
		case Subtract:
			r = a - *b
		case Multiply:
			r = a * *b
		case Divide:
			if *b == 0 {
				return 0, ErrDivisionByZero
			}
			r = a / *b
		case Power:
			r = math.Pow(a, *b)
		case Percentage:
			r = a / 100 * *b
		}
	}

	if math.IsNaN(r) || math.IsInf(r, 0) {
		return 0, ErrNotFinite
	}
	return r, nil
}
