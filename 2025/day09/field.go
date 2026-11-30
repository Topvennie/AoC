package main

import (
	"math"
	"slices"
)

type coordinate struct {
	x int
	y int
}

func (c coordinate) size(c2 coordinate) int {
	return int(math.Abs(float64(c.x-c2.x))+1) * int(math.Abs(float64(c.y-c2.y))+1)
}

type field struct {
	previous *coordinate // The previously added coordinate

	xMap map[int][]int // Key -> x, Value -> y slice
	yMap map[int][]int // Key -> y, Value -> x slice
}

func newField() *field {
	return &field{
		previous: nil,
		xMap:     make(map[int][]int),
		yMap:     make(map[int][]int),
	}
}

func (f *field) add(c coordinate) {
	yValues, ok := f.xMap[c.x]
	if !ok {
		yValues = []int{}
	}
	if !slices.Contains(yValues, c.y) {
		yValues = append(yValues, c.y)
	}
	f.xMap[c.x] = yValues

	xValues, ok := f.yMap[c.y]
	if !ok {
		xValues = []int{}
	}
	if !slices.Contains(xValues, c.x) {
		xValues = append(xValues, c.x)
	}
	f.yMap[c.y] = xValues

	// Connect with the previous one
	if f.previous != nil {
		if c.y == f.previous.y {
			start := *f.previous
			end := c
			if end.x < start.x {
				start = c
				end = *f.previous
			}

			for i := start.x + 1; i < end.x; i++ {
				yValues, ok := f.xMap[i]
				if !ok {
					yValues = []int{}
				}
				if !slices.Contains(yValues, c.y) {
					yValues = append(yValues, c.y)
				}
				f.xMap[i] = yValues
			}
		} else {
			start := *f.previous
			end := c
			if end.y < start.y {
				start = c
				end = *f.previous
			}

			for i := start.y + 1; i < end.y; i++ {
				xValues, ok := f.yMap[i]
				if !ok {
					xValues = []int{}
				}
				if !slices.Contains(xValues, c.x) {
					xValues = append(xValues, c.x)
				}
				f.yMap[i] = xValues
			}
		}
	}

	f.previous = &c
}

func (f *field) end() {
	for _, v := range f.xMap {
		slices.Sort(v)
	}

	for _, v := range f.yMap {
		slices.Sort(v)
	}
}

func (f *field) raycastY(c coordinate) bool {
	xValues, ok := f.yMap[c.y]
	if !ok {
		return false
	}

	in := false
	for _, x := range xValues {
		if x == c.x {
			in = true
			break
		}

		if x > c.x {
			break
		}

		in = !in
	}

	return in
}

func (f *field) raycastX(c coordinate) bool {
	yValues, ok := f.xMap[c.x]
	if !ok {
		return false
	}

	in := false
	for _, y := range yValues {
		if y == c.y {
			in = true
			break
		}

		if y > c.y {
			break
		}

		in = !in
	}

	return in
}

func (f *field) isIn(c coordinate) bool {
	return f.raycastX(c) || f.raycastY(c)
}
