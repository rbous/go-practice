package main

import "fmt"

type Car struct {
	Make     string
	Model    string
	Odometer int
}

func (car *Car) Drive(km int) {
	car.Odometer += km
}

func (car *Car) Describe() string {
	return fmt.Sprintf("%s %s — %d km", car.Make, car.Model, car.Odometer)
}

func main() {
	car := Car{
		Make:     "Toyota",
		Model:    "Corolla",
		Odometer: 15000,
	}

	car.Drive(1)
	car.Drive(1)
	fmt.Println(car.Describe())
}
