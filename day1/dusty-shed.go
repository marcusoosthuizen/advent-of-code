package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Count struct {
	number string
	count  int
}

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

func get_counts(input string) []Count {
	input_list := read_input(input)
	counter := []Count{}

	var found bool
	// for each line
	for i := 0; i < len(input_list); i++ {
		found = false

		// if number has already been seen; increment its count, set found to true & break
		for j := 0; j < len(counter); j++ {
			if counter[j].number == input_list[i] {
				counter[j].count++
				found = true
				break
			}
		}
		// if not seen yet, add to counter
		if !found {
			counter = append(counter, Count{number: input_list[i], count: 1})
		}
	}

	return counter

}

func mult_freq(input string) int {
	counter := get_counts(input)

	// gets the top 3 most frequent ids
	top := []Count{Count{"", 0}, Count{"", 0}, Count{"", 0}}
	for i := 0; i < len(counter); i++ {
		if counter[i].count > top[0].count {
			top[2] = top[1]
			top[1] = top[0]
			top[0] = counter[i]
		} else if counter[i].count > top[1].count {
			top[2] = top[1]
			top[1] = counter[i]
		} else if counter[i].count > top[2].count {
			top[2] = counter[i]
		}
	}

	// converts numbers to integers
	var num1, num2, num3 int
	num1, err1 := strconv.Atoi(top[0].number)
	if err1 != nil {
		panic(err1)
	}
	num2, err2 := strconv.Atoi(top[1].number)
	if err2 != nil {
		panic(err2)
	}
	num3, err3 := strconv.Atoi(top[2].number)
	if err3 != nil {
		panic(err3)
	}

	return num1 * num2 * num3
}

func mult_infreq(input string) int {
	counter := get_counts(input)

	// gets the top 3 most infrequent ids
	top := []Count{Count{"", 0}, Count{"", 0}, Count{"", 0}}
	for i := 0; i < len(counter); i++ {
		if counter[i].count < top[0].count || top[0].count == 0 {
			top[2] = top[1]
			top[1] = top[0]
			top[0] = counter[i]
		} else if counter[i].count < top[1].count || top[0].count == 0 {
			top[2] = top[1]
			top[1] = counter[i]
		} else if counter[i].count < top[2].count || top[0].count == 0 {
			top[2] = counter[i]
		}
	}

	// converts numbers to integers
	var num1, num2, num3 int
	num1, err1 := strconv.Atoi(top[0].number)
	if err1 != nil {
		panic(err1)
	}
	num2, err2 := strconv.Atoi(top[1].number)
	if err2 != nil {
		panic(err2)
	}
	num3, err3 := strconv.Atoi(top[2].number)
	if err3 != nil {
		panic(err3)
	}

	return num1 * num2 * num3
}

func main() {
	println("Multiplied Frequents: ", mult_freq("id_list.txt"))
	println("Multiplied Infrequents: ", mult_infreq("id_list.txt"))
}
