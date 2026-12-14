package main

import (
	"bufio"
	"os"
	"slices"
	"strings"
)

func read_input(input_file string) []string {
	// reads file and returns each line as a list of strings
	f, err := os.Open(input_file)
	if err != nil {
		panic(err)
	}
	r := bufio.NewReader(f)
	var input_list []string
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.Fields(line)[0]
		input_list = append(input_list, line)
	}

	return input_list
}

func barcode(input []rune) int {
	// scan for types of characters in string
	runes := []rune{}
	var seen bool
	for _, val := range input {
		seen = false
		for _, rune := range runes {
			if rune == val {
				seen = true
			}
		}
		if !seen && val != '?' {
			runes = append(runes, val)
		}
	}
	if len(runes) == 0 {
		return 1
	}

	test := []rune{runes[0]}
	var equal bool
	for len(test) <= len(input) {
		// checks if code works
		equal = true
		for i := range input {
			if input[i] != test[i%len(test)] && input[i] != '?' {
				equal = false
				break
			}
		}
		if equal {
			return len(test)
		}

		// increments code
		var carry bool
		for i := len(test) - 1; i >= 0; i-- {
			carry = false
			for j := range runes {
				if j == len(runes)-1 {
					carry = true
					test[i] = runes[0]
					break
				}
				if runes[j] == test[i] {
					test[i] = runes[j+1]
					break
				}
			}
			if !carry {
				break
			}
		}
		if carry {
			for i := range test {
				test[i] = runes[0]
			}
			test = append(test, runes[0])
			println(len(test), "/", len(input))

		}

		/*for i := range test {
			print(string(test[i]))
		}
		print("\n")*/
	}
	return len(input)
}

// optimised approach because the brute force approach above wasn't handling the thousands of runes long input
func optimised_barcode(input []rune) int {
	var test []rune
	var match bool
	for i := range input {
		test = slices.Clone(input[:i+1])
		match = true
		for j := range input {
			if input[j] != test[j%len(test)] && input[j] != '?' {
				if test[j%len(test)] == '?' {
					test[j%len(test)] = input[j]
				} else {
					match = false
					break
				}
			}
		}
		if match {
			return i + 1
		}
	}
	return len(input)
}

func codes(input [][]rune) int {
	count := 0
	for _, code := range input {
		count += optimised_barcode(code)
	}
	return count
}

func main() {
	input := read_input("codes.txt")
	runes_input := [][]rune{}
	for _, val := range input {
		runes_input = append(runes_input, []rune(val))
	}
	println("Required Instructions (Multiple Barcodes): ", codes(runes_input))

	long_input := ""
	for _, val := range input {
		long_input += val
	}
	println("Required Instructions (Single Barcode): ", codes([][]rune{[]rune(long_input)}))
}
