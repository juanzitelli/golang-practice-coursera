package main

import (
	"fmt"
	"math"
)

func main() {

	var seconds int

	fmt.Printf("Enter time to calculate displacement with 10 acceleration,  2 velocity and 1 initial diplacement:\n")

	_, err := fmt.Scanf("%d", &seconds)

	if err != nil {
		fmt.Printf("Error reading input.\n")
		return
	}

	acceleration, velocity, displacement := 10, 2, 1
	fn := GenDisplaceFn(float64(acceleration), float64(velocity), float64(displacement))
	finalDisplacement := fn(float64(seconds))

	fmt.Printf("The displacement after %d seconds is %f \n", seconds, finalDisplacement)
}

func GenDisplaceFn(a, v, s float64) func(float64) float64 {
	return func(t float64) float64 {
		return 0.5*a*math.Pow(t, 2) + v*t + s
	}
}
