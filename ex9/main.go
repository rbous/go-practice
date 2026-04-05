package main

import (
	"errors"
	"math"
	"fmt"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("b cannot be 0")
	}
	return a/b, nil
}

func squareRoot(n float64) (float64, error){
	if n < 0 {
		return 0, errors.New("n cannot be negative")
	}
	return math.Sqrt(n), nil
}

func main() {
	a, b := 2.0, 0.0
	_, err := divide(a, b)
	if err != nil {
		fmt.Printf("error: %v\n", err)
	}
	_, err = squareRoot(-4)
	if err != nil {
		fmt.Printf("error: %v\n", err)
	}
}