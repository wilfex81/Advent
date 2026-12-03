package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	data, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer data.Close()

	var nums []int

	// iterate over the data
	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		for _, f := range fields {
			n, err := strconv.Atoi(f)
			if err == nil {
				nums = append(nums, n)
			}
		}
	}
	// Count frequencies
	freq := make(map[int]int)
	for _, n := range nums {
		freq[n]++
	}

	// Build slice of (value, count) pairs and sort by count desc
	type entry struct {
		val   int
		count int
	}
	var entries []entry
	for v, c := range freq {
		entries = append(entries, entry{v, c})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			return entries[i].count > entries[j].count
		}
		return entries[i].val < entries[j].val // tie-break by value
	})

	// Print top 3
	topN := 3
	if len(entries) < topN {
		topN = len(entries)
	}
	fmt.Println("\nTop 3 most frequent:")
	for i := 0; i < topN; i++ {
		fmt.Printf("  %d (appears %d times)\n", entries[i].val, entries[i].count)
	}
	product := entries[0].val * entries[1].val * entries[2].val
	fmt.Println("Product of top 3:", product)

	// Bottom 3:
	bottomN := 3
	if len(entries) < bottomN {
		bottomN = len(entries)
	}
	fmt.Println("\n3 least common:")
	for i := 0; i < bottomN; i++ {
		idx := len(entries) - 1 - i
		fmt.Printf("  %d (appears %d times)\n", entries[idx].val, entries[idx].count)
	}
	least_common := entries[len(entries)-1].val * entries[len(entries)-2].val * entries[len(entries)-3].val
	fmt.Println("least_common 3:", least_common)

	if err := scanner.Err(); err != nil {
		fmt.Println("Error scanning file:", err)
	}

}
