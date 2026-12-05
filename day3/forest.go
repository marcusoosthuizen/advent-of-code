package main

import (
	"bufio"
	"os"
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

func squares(y, x, limit int, input [][]rune) int {
	count := 0
	for i := 1; i < limit; i++ {
		if input[y+i][x] == '#' && input[y][x+i] == '#' && input[y+i][x+i] == '#' {
			count++
		}
	}
	return count
}

func rot_squares(y, x, limit int, input [][]rune) int {
	count := 0
	for i := 1; i < limit; i++ {
		for rot := 0; rot < i; rot++ {
			if input[y][x+rot] == '#' && input[y+i-rot][x] == '#' && input[y+rot][x+i] == '#' && input[y+i][x+i-rot] == '#' {
				count++
			}
		}
	}

	return count
}

func trees(input [][]rune, rot bool) int {
	count := 0
	for y := range input {
		for x := range input[y] {
			if input[y][x] == '#' && !rot {
				count += squares(y, x, min(len(input)-y, len(input[y])-x), input)
			} else if rot {
				count += rot_squares(y, x, min(len(input)-y, len(input[y])-x), input)
			}

		}
	}

	return count
}

func main() {
	file_output := read_input("trees.txt")

	input := [][]rune{}
	for _, val := range file_output {
		input = append(input, []rune(val))
	}
	println("Squares in the forest: ", trees(input, false))        // 283
	println("Rotated squares in the forest: ", trees(input, true)) // 947
}
