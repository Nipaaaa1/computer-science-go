package sort

import (
	"testing"
)

func TestBubble(t *testing.T) {
	arr := []int{5, 3, 4, 1, 2}
	slice := Bubble(arr)
	expected := []int{1, 2, 3, 4, 5}

	for i := range expected {
		if slice[i] != expected[i] {
			t.Fail()
			break
		}
	}
}

func TestSelection(t *testing.T) {
	arr := []int{5, 2, 4, 3, 6}
	result := Selection(arr)
	expected := []int{2, 3, 4, 5, 6}

	for i := range expected {
		if result[i] != expected[i] {
			t.Fail()
			break
		}
	}
}

func TestInsertion(t *testing.T) {
	arr := []int{5, 2, 4, 3, 6}
	result := Insertion(arr)
	expected := []int{2, 3, 4, 5, 6}

	for i := range expected {
		if result[i] != expected[i] {
			t.Fail()
			break
		}

	}
}
