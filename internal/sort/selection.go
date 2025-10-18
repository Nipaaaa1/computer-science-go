package sort

import "fmt"

func Selection(input []int) []int {
	length := len(input)
	for j := 0; j < length-1; j++ {
		inputMin := j
		for i := j + 1; i < length; i++ {
			if input[i] < input[inputMin] {
				inputMin = i
			}
		}
		if inputMin != j {
			temp := input[inputMin]
			input[inputMin] = input[j]
			input[j] = temp
		}
	}

	fmt.Println("Result:", input)
	return input
}
