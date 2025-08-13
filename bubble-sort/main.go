package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	nums := []int{}

	var inputString string

	fmt.Print("Enter a sequence of up to 10 numbers like this: 1,2,123,1,3 to sort it in DESC order: \n")

	_, err := fmt.Scan(&inputString)

	if err != nil {
		fmt.Print("Error reading input")
		return
	}

	splitStr := strings.Split(inputString, ",")

	if len(splitStr) > 10 {
		splitStr = splitStr[0:11]
	}

	for i := 0; i < len(splitStr); i++ {
		num, err := strconv.Atoi(splitStr[i])
		if err != nil {
			fmt.Print("Error parsing input")
			return
		}
		nums = append(nums, num)
	}

	BubbleSort(&nums)

}

func BubbleSort(numsPtr *[]int) {

	nums := *numsPtr

	for i := 0; i < len(nums); i++ {
		for j := 0; j < len(nums)-1; j++ {
			if nums[i] < nums[j] {
				Swap(&nums[i], &nums[j])
			}
		}
	}

	fmt.Print(nums)
}

func Swap(aPtr, bPtr *int) {
	tmp := *aPtr
	*aPtr = *bPtr
	*bPtr = tmp
}

var f func(string) int

func test(x string) int {

return len(x)

}

func main() {

f = test

}