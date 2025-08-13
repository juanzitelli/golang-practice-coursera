package main

import (
	"fmt"
)

type Animal struct {
	food       string
	locomotion string
	noise      string
}

func (animal Animal) Eat() string {
	return animal.food
}

func (animal Animal) Speak() string {
	return animal.noise
}

func (animal Animal) Move() string {
	return animal.locomotion
}

func main() {

	animals := map[string]Animal{
		"bird":  {food: "worms", locomotion: "fly", noise: "peep"},
		"cow":   {food: "grass", locomotion: "walk", noise: "moo"},
		"snake": {food: "mice", locomotion: "slither", noise: "hss"},
	}

	actions := map[string]func(Animal) string{
		"eat":   Animal.Eat,
		"move":  Animal.Move,
		"speak": Animal.Speak,
	}

	for i := 0; 1 != 2; i++ {
		var animalInput, actionInput string
		fmt.Print("> ")
		_, err := fmt.Scanf("%s %s", &animalInput, &actionInput)

		if err != nil {
			fmt.Printf("Error reading input")
			return
		}

		animal, animalExists := animals[animalInput]

		if !animalExists {
			continue
		}

		action, actionExists := actions[actionInput]

		if !actionExists {
			continue
		}

		fmt.Printf("%s\n", action(animal))
	}

}
