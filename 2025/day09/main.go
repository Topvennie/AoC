package main

import (
	"container/heap"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var part int
	var input string
	flag.IntVar(&part, "p", 1, "Part 1 or 2")
	flag.StringVar(&input, "i", "input.txt", "Location of the input file")
	flag.Parse()

	file, _ := os.ReadFile(input)
	data := strings.TrimSpace(string(file))

	fmt.Printf("Running part: %d with input file: %s\n", part, input)

	if part == 1 {
		solve1(data)
		return
	}

	solve2(data)
}

func solve1(input string) {
	tiles := make([]coordinate, 0)

	largest := 0

	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.Split(line, ",")
		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])
		tile := coordinate{x: x, y: y}

		for _, t := range tiles {
			size := t.size(tile)
			if size > largest {
				largest = size
			}
		}

		tiles = append(tiles, tile)
	}

	fmt.Println(largest)
}

func solve2(input string) {
	tiles := make([]coordinate, 0)

	pq := make(PriorityQueue, 0)
	heap.Init(&pq)

	f := newField()

	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.Split(line, ",")
		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])
		tile := coordinate{x: x, y: y}

		for _, t := range tiles {
			size := t.size(tile)
			item := &item{
				value:    [2]coordinate{t, tile},
				priority: size,
			}
			heap.Push(&pq, item)
		}

		f.add(tile)

		tiles = append(tiles, tile)
	}

	f.add(tiles[0])
	f.end()

	fmt.Printf("%+v\n", *f)

	in := f.isIn(coordinate{x: 5004, y: 65197})
	fmt.Println(in)

	coords := [2]coordinate{{x: 4304, y: 65197}, {x: 94926, y: 50372}}

	start := coords[0]
	end := coords[1]
	if end.y < start.y {
		start = coords[1]
		end = coords[0]
	}

	yIn := true

	for i := start.y + 1; i < end.y; i++ {
		if !f.isIn(coordinate{x: start.x, y: i}) {
			yIn = false
			break
		}
		if !f.isIn(coordinate{x: end.x, y: i}) {
			yIn = false
			break
		}
	}

	if !yIn {
		fmt.Println("Not y")
	}

	// Go over x sides
	start = coords[0]
	end = coords[1]
	if end.x < start.x {
		start = coords[1]
		end = coords[0]
	}

	xIn := true
	for i := start.x + 1; i < end.x; i++ {
		if !f.isIn(coordinate{x: i, y: start.y}) {
			fmt.Println(coordinate{x: i, y: start.y})
			xIn = false
			break
		}
		if !f.isIn(coordinate{x: i, y: end.y}) {
			fmt.Println(coordinate{x: i, y: end.y})
			xIn = false
			break
		}
	}

	if !xIn {
		fmt.Println("Not x")
	}

	fmt.Println("Is in")

	// start := time.Now()
	// count := 0

	// for {
	// 	coords := heap.Pop(&pq).(*item).value.([2]coordinate)
	//
	// 	count++
	// 	if count%10 == 0 {
	// 		fmt.Println(time.Since(start) / time.Duration(count))
	// 	}
	//
	// 	// Go over y sides
	// 	start := coords[0]
	// 	end := coords[1]
	// 	if end.y < start.y {
	// 		start = coords[1]
	// 		end = coords[0]
	// 	}
	//
	// 	yIn := true
	//
	// 	for i := start.y + 1; i <= end.y; i++ {
	// 		if !f.isIn(coordinate{x: start.x, y: i}) {
	// 			yIn = false
	// 			break
	// 		}
	// 		if !f.isIn(coordinate{x: end.x, y: i}) {
	// 			yIn = false
	// 			break
	// 		}
	// 	}
	//
	// 	if !yIn {
	// 		continue
	// 	}
	//
	// 	// Go over x sides
	// 	start = coords[0]
	// 	end = coords[1]
	// 	if end.x < start.x {
	// 		start = coords[1]
	// 		end = coords[0]
	// 	}
	//
	// 	xIn := true
	// 	for i := start.x + 1; i <= end.x; i++ {
	// 		if !f.isIn(coordinate{x: i, y: start.y}) {
	// 			xIn = false
	// 			break
	// 		}
	// 		if !f.isIn(coordinate{x: i, y: end.y}) {
	// 			xIn = false
	// 			break
	// 		}
	// 	}
	//
	// 	if !xIn {
	// 		continue
	// 	}
	//
	// 	// We found it
	// 	fmt.Println(coords[0].size(coords[1]))
	//
	// 	return
	// }
}
