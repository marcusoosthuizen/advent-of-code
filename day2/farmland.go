package main

import (
	"bufio"
	"os"
	"strings"
)

func read_input(input_file string) string {
	// reads file and returns each line as a list of strings
	f, err := os.Open(input_file)
	if err != nil {
		panic(err)
	}
	r := bufio.NewReader(f)
	line, err := r.ReadString('\n')
	if err != nil {
		panic(err)
	}
	line = strings.Fields(line)[0]
	return line
}

// i can't be bothered to comment all of this

func travel(from, to rune, checkpoints []rune) int {
	count := -1
	for {
		for _, val := range checkpoints {
			if count >= 0 {
				count++
				if val == to {
					return count
				}
			} else if val == from {
				count = 0
			}
		}
	}
}

func distance(input []rune) int {
	Checkpoints := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	distance := travel('r', input[0], Checkpoints)
	for i := 1; i < len(input); i++ {
		distance += travel(input[i-1], input[i], Checkpoints)
	}
	return distance
}

func longest(input []rune) int {
	counts := map[rune]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}
	for _, val := range input {
		counts[val]++
	}
	return counts['r']*6 + (counts['v']-1)*6 + (counts['b']-1)*6 + (counts['g']-1)*6 + (counts['y']-1)*6 + (counts['o']-1)*6 + 25 // this solution i'm proud of tho
}

func main() {
	println("distance travelled by robot:", distance([]rune(read_input("checkpoints.txt"))))
	println("longest distance that can be travelled:", longest([]rune(read_input("checkpoints.txt"))))
}
