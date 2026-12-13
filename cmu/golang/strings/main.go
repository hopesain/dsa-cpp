package main

import "fmt"

// Gorilla-style programming practice.
// Implement each function below, then call it from main to test it.

// Problem 1: Reverse a String
// Accept a string and reverse it without using a built-in reverse function.
// Example: Gorilla -> alliroG.
// TODO: Implement the function. Add edge-case handling and test your solution.
func reverseString(value string) string {
	// TODO

	return ""
}

// Problem 2: Palindrome String
// Determine whether a string is a palindrome.
// Example: madam -> Palindrome. State whether comparison is case-sensitive and handle spaces
// consistently.
// TODO: Implement the function. Add edge-case handling and test your solution.
func isPalindromeString(value string) bool {
	// TODO

	return false
}

// Problem 3: Count Vowels and Consonants
// Accept a string and count its vowels and consonants. Ignore spaces, numbers and
// punctuation.
// TODO: Implement the function. Add edge-case handling and test your solution.
func countVowelsConsonants(value string) (int, int) {
	// TODO

	return 0, 0
}

// Problem 4: Count Words
// Accept a sentence and determine the number of words it contains.
// Example: I love programming -> 3. Handle repeated spaces.
// TODO: Implement the function. Add edge-case handling and test your solution.
func countWords(sentence string) int {
	// TODO

	return 0
}

// Problem 5: Character Frequency
// Accept a string and count how frequently each character occurs.
// Example: banana -> b: 1, a: 3, n: 2. Preserve or document the order used for output.
// TODO: Implement the function. Add edge-case handling and test your solution.
func characterFrequency(value string) map[rune]int {
	// TODO

	return map[rune]int{}
}

// Problem 6: Anagram Checker
// Accept two strings and determine whether they are anagrams. Ignore spaces and letter case.
// Example: listen and silent -> Anagram.
// TODO: Implement the function. Add edge-case handling and test your solution.
func areAnagrams(first, second string) bool {
	// TODO
	return false
}

// Problem 7: First Non-Repeating Character
// Given a string, find the first character that appears only once. If none exists, report
// that clearly.
// Example: swiss -> w.
// TODO: Implement the function. Add edge-case handling and test your solution.
func firstNonRepeatingCharacter(value string) (rune, bool) {
	// TODO

	return 0, false
}

func main() {
	// Call and test your implementations here.
	fmt.Println("Practice file ready")
}
