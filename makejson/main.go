package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	fmt.Print("hi\n")
	var name, addr string

	fmt.Print("Enter name: \n")
	fmt.Scanf("%s", &name)
	fmt.Print("Enter address: \n")
	fmt.Scanf("%s", &addr)

	userMap := make(map[string]string)

	userMap["address"] = addr
	userMap["name"] = name

	userMapJson, err := json.Marshal(userMap)

	if err != nil {
		fmt.Print("Error parsing JSON")
		return
	}

	fmt.Printf("The output is: %s \n", &userMapJson)

}
