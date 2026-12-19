package main

import (
	"bufio"
	"math"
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

func create_grid(nodes []string) map[string][]string {
	grid := map[string][]string{}

	var runes []rune
	for _, node := range nodes {
		runes = []rune(node)
		index := slices.Index(runes, '-')
		num := string(runes[:index])
		nums := strings.Split(string(runes[index+1:]), ",")
		for _, n := range nums {
			if !slices.Contains(grid[num], n) {
				grid[num] = append(grid[num], n)
			}
			if !slices.Contains(grid[n], num) {
				grid[n] = append(grid[n], num)
			}
		}
	}
	return grid
}

func middle(nodes []string) string {
	grid := create_grid(nodes)

	for len(grid) > 1 {
		max := 0.0
		for _, nodes := range grid {
			max = math.Max(max, float64(len(nodes)))
		}
		for _, nodes := range grid["26"] {
			println(nodes)
		}
		println()
		max_int := int(max)
		deletion := []string{}
		for key, nodes := range grid {
			if len(nodes) != max_int {
				deletion = append(deletion, key)
			}
		}

		for _, key := range deletion {
			delete(grid, key)
		}
		for n, nodes := range grid {
			for _, key := range deletion {
				i := slices.Index(nodes, key)
				if i >= 0 {
					grid[n] = slices.Delete(grid[n], i, i+1)
				}
			}
		}
	}
	for key := range grid {
		return key
	}
	return "nil"
}

func make_coord_grid(grid map[string][]string) [][]string {
	coord_grid := make([][]string, int(math.Sqrt(float64(len(grid)))))
	for i := range coord_grid {
		coord_grid[i] = make([]string, int(math.Sqrt(float64(len(grid)))))
	}

	target := "None"
	prev_target := "None"
	first_target := "None"
	for key, nodes := range grid {
		if len(nodes) == 2 {
			target = key
			first_target = key
			break
		}
	}

	x, y, d := 0, 0, 2
	for len(grid) > 1 {
		coord_grid[x][y] = target
		for _, node := range grid[target] {
			if len(grid[node]) == 3 && node != prev_target {
				prev_target = target
				target = node
				x += (d - 1) % 2
				y += d % 2
				break
			} else if len(grid[node]) == 2 && node != prev_target && node != first_target {
				prev_target = target
				target = node
				x += (d - 1) % 2
				y += d % 2
				d--
				break
			} else if node == first_target && node != prev_target {
				println(x, " ", y, " ", target, " ", prev_target)
				println(grid[target][0], " ", grid[target][1])
				for _, n := range grid[target] {
					if len(grid[n]) == 4 {
						x++
						d = 2
						target = n
						first_target = n
						for _, n2 := range grid[prev_target] {
							if len(grid[n2]) == 4 {
								prev_target = n2
								break
							}
						}
						break
					}
				}

				deletion := []string{}
				for key, nodes := range grid {
					if len(nodes) != 4 {
						deletion = append(deletion, key)
					}
				}

				for _, key := range deletion {
					delete(grid, key)
				}
				for n, nodes := range grid {
					for _, key := range deletion {
						i := slices.Index(nodes, key)
						if i >= 0 {
							grid[n] = slices.Delete(grid[n], i, i+1)
						}
					}
				}
				println(x, " ", y, " ", target, " ", prev_target)
				println(grid[target][0], " ", grid[target][1])
			}
		}
	}
	coord_grid[x][y] = target
	return coord_grid
}

// 2,1,0,-1
//	x=(d-1)%2 -> 1,0,-1,0
//	y=d%2 -> 0,1,0,-1

func main() {
	nodes := read_input("nodes.txt")

	// to find the middle, just keep removing the nodes with the
	// fewest connections (the ones on the outside) and eventually
	// you will be left with the middle one
	println("Middle of grid is ", middle(nodes))

	// make a double slice of 41 size and then assign coords to the outer nodes and then delete them like you did for the middle thing to get relative coords. Then attempt to update the relative coords with the given ones either x = x, y = y or x = y, y = x or x = -x, y = -y or x = -y, y = -x
	// coord_grid := make_coord_grid(create_grid(nodes))
	// println(coord_grid)
	// could not get part 2 to work idk what went wrong but i've been doing this for way too long now
}
