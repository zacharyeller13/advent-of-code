package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "provide input file arg and 'least' | 'most'")
		os.Exit(1)
	}

	filename := os.Args[1]
	order := os.Args[2]
	if order != "least" && order != "most" {
		fmt.Fprintln(os.Stderr, "order should be 'least' or 'most'")
		os.Exit(1)
	}

	fd, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening file: %s\n", err)
		os.Exit(1)
	}
	defer fd.Close()

	// For larger data could use bufio.NewScanner and `for scanner.Scan() {}`
	buf, err := io.ReadAll(fd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %s\n", err)
		os.Exit(1)
	}
	ids := []int{}
	for line := range strings.Lines(string(buf)) {
		line = strings.TrimSuffix(line, "\n")
		id, err := strconv.Atoi(line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error converting int: %s\n line: %s", err, line)
			os.Exit(1)
		}
		ids = append(ids, id)
	}

	counter := toMap(ids)
	var outIDs []int
	if order == "most" {
		outIDs = mostCommon(counter, 3)
	} else {
		outIDs = leastCommon(counter, 3)
	}

	fmt.Println(outIDs)
	answer := 1
	for _, id := range outIDs {
		answer *= id
	}
	fmt.Println(answer)
}

func toMap(ids []int) map[int]int {
	counter := make(map[int]int, len(ids))
	for _, id := range ids {
		counter[id] += 1
		fmt.Println(id, counter[id])
	}
	return counter
}

func mostCommon(m map[int]int, n int) []int {
	keys := make([]int, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		return m[keys[i]] > m[keys[j]]
	})
	return keys[:n]
}

func leastCommon(m map[int]int, n int) []int {
	keys := make([]int, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		return m[keys[i]] < m[keys[j]]
	})
	return keys[:n]
}
