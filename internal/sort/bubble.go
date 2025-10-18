package sort

import "fmt"

func Bubble(input []int) []int {
	length := len(input)

	for i := 0; i < length-1; i++ {
		for j := 0; j < length-i-1; j++ {
			if input[j] > input[j+1] {
				temp := input[j]
				input[j] = input[j+1]
				input[j+1] = temp
			}
		}
	}

	fmt.Println("Result:", input)
	return input
}
