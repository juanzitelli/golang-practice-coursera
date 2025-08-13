package main

import (
	"fmt"
	"os"
	"strings"
)

type User struct {
	firstName string
	lastName  string
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	names, err := os.ReadFile("names.txt")
	check(err)
	namesArray := strings.Split(string(names), "\n")

	users := make([]User, len(namesArray))

	for i := 0; i < len(namesArray); i++ {
		userData := strings.Split(namesArray[i], " ")

		firstName := userData[0]
		lastName := userData[1]

		user := User{firstName: firstName, lastName: lastName}

		users[i] = user
	}

	for i := 0; i < len(users); i++ {
		user := users[i]

		fmt.Printf("User #%d first name is %s and it's last name is %s. \n", i, user.firstName, user.lastName)
	}

}
