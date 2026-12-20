package main

import (
	"fmt"
)

type Input struct {
	Times []int `json:"times"`
	Size  int   `json:"size"`
	Wait  int   `json:"wait"`
}

// Batches batches timestamped jobs by size and maximum waiting time.
func Batches(in Input) ([][]int, error) {
	var zero [][]int
	if in.Size <= 0 || in.Wait <= 0 {
		return zero, fmt.Errorf("invalid batch bounds")
	}
	out := [][]int{}
	start := 0
	for i, t := range in.Times {
		if t < 0 || i > 0 && t < in.Times[i-1] {
			return zero, fmt.Errorf("unsorted arrival times")
		}
		if i-start == in.Size || t-in.Times[start] >= in.Wait {
			out = append(out, in.Times[start:i])
			start = i
		}
	}
	if start < len(in.Times) {
		out = append(out, in.Times[start:])
	}
	return out, nil
}
