package main

import "fmt"

// Gorilla-style programming practice.
// Implement each function below, then call it from main to test it.

// Problem 1: Binary Search
// Given a sorted array and a target value, implement binary search and return the target's
// index, or a not-found value.
// Example: [2, 4, 6, 8, 10, 12], target 8 -> index 3. Do not use built-in search functions.
// TODO: Implement the function. Add edge-case handling and test your solution.
func binarySearch(values []int, target int) int {
	// TODO

	return 0
}

// Problem 2: Bubble Sort
// Implement bubble sort to arrange an array in ascending order.
// Example: [5, 2, 8, 1, 3] -> [1, 2, 3, 5, 8]. Do not use built-in sorting functions.
// TODO: Implement the function. Add edge-case handling and test your solution.
func bubbleSort(values []int) {
	// TODO
}

// Problem 3: Two Sum
// Given an array of integers and a target sum, find two distinct elements whose sum equals
// the target. Clearly report if no pair exists.
// Example: [2, 7, 11, 15], target 9 -> 2 and 7.
// TODO: Implement the function. Add edge-case handling and test your solution.
func twoSum(values []int, target int) (int, int, bool) {

	return 0, 0, false
	// TODO
}

// Problem 4: Move Zeros to the End
// Move all zeros to the end of an array while preserving the relative order of non-zero
// elements.
// Example: [0, 1, 0, 3, 12] -> [1, 3, 12, 0, 0].
// TODO: Implement the function. Add edge-case handling and test your solution.
func moveZerosToEnd(values []int) {
	// TODO
}

// Problem 5: Balanced Parentheses
// Given a string containing (), {} and [], determine whether the brackets are balanced. Use
// a stack.
// Example: {[()]} -> Balanced; {[(])} -> Not balanced.
// TODO: Implement the function. Add edge-case handling and test your solution.
func areBracketsBalanced(value string) bool {
	// TODO

	return false
}

func main() {
	// Call and test your implementations here.
	fmt.Println("Practice file ready")
}
