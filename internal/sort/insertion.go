package sort

import "fmt"

func Insertion(input []int) []int {
	for i := 1; i < len(input); i++ {
		key := input[i]
		j := i - 1

		for j >= 0 && key < input[j] {
			input[j+1] = input[j]
			j -= 1
		}

		input[j+1] = key
	}

	fmt.Println("Result:", input)
	return input
}
