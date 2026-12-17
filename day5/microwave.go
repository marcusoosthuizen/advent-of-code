package main

import (
	"bufio"
	"os"
	"slices"
	"strconv"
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
	return line
}

func convert(digits []rune) int {
	n := 0
	for _, r := range digits {
		n = n*10 + int(r-'0')
	}
	return n
}

func oct(num int) int {
	remain := []int{}
	for num != 0 {
		remain = append(remain, num%8)
		num /= 8
	}
	reversed := 0
	for i := range slices.Backward(remain) {
		reversed = reversed*10 + remain[i]
	}
	return reversed

}

func back(num int) int {
	runes := []rune(strconv.Itoa(num))
	if len(runes) <= 1 {
		return 0
	}
	return convert(runes[:len(runes)-1])

}

func swap(num1, num2 rune, num int) int {
	runes := []rune(strconv.Itoa(num))
	for i, rune := range runes {
		if rune == num1 {
			runes[i] = num2
		}
	}
	return convert(runes)
}

func press(button string, num int) int {
	runes := []rune(button)
	switch runes[1] {
	case '*':
		return num * convert(runes[2:len(runes)-1])
	case '/':
		return num / convert(runes[2:len(runes)-1])
	case 'o':
		return oct(num)
	case 'b':
		return back(num)
	default:
		for i, rune := range runes {
			if rune == '>' {
				return swap(runes[i-2], runes[i+1], num)
			}
		}
		return convert(append([]rune(strconv.Itoa(num)), runes[1]))
	}
}

func three_combos(buttons []string) int {
	uniques := []int{}

	var num int
	for _, i := range buttons {
		num = press(i, 0)
		if !slices.Contains(uniques, num) {
			uniques = append(uniques, num)
		}
	}

	for _, i := range buttons {
		for _, j := range buttons {
			num = press(i, press(j, 0))
			if !slices.Contains(uniques, num) {
				uniques = append(uniques, num)
			}
		}
	}

	for _, i := range buttons {
		for _, j := range buttons {
			for _, k := range buttons {
				num = press(i, press(j, press(k, 0)))
				if !slices.Contains(uniques, num) {
					uniques = append(uniques, num)
				}
			}
		}
	}

	sum := 0
	for _, n := range uniques {
		sum += n
	}
	return sum

}

func inf_combo(buttons []string, uniques *[]int, sum int) {
	var num int
	for _, button := range buttons {
		num = press(button, sum)
		if !slices.Contains(*uniques, num) && num < 10000 {
			*uniques = append(*uniques, num)
			inf_combo(buttons, uniques, num)
		}
	}
}

func inf_combos(buttons []string) int {
	uniques := []int{}
	inf_combo(buttons, &uniques, 0)

	sum := 0
	for _, n := range uniques {
		sum += n
	}
	return sum
}

func main() {
	input := read_input("buttons.txt")
	println("Sum of Distinct Numbers up to 3 Combos: ", three_combos(strings.Fields(input)))
	println("Sum of Distinct Numbers up to Inf Combos: ", inf_combos(strings.Fields(input)))
}

// originally made combo function only go up to three (three_combos) but later had to make it do infinite (inf_combos)
