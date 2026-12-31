package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

var (
	wg sync.WaitGroup
	m  sync.Mutex
)
var FinalRes = make(map[int]int)

func GetInput(file string) []int {
	data, _ := os.ReadFile(file)

	var nums []int

	for _, field := range strings.Fields(string(data)) {
		num, _ := strconv.Atoi(field)
		nums = append(nums, num)
	}
	return nums
}

func Parser(low, high int, nums []int) {
	defer wg.Done()

	for i := low; i < high; i++ {
		m.Lock()
		FinalRes[nums[i]] += 1
		m.Unlock()
	}
}

func main() {
	// get the inputs
	nums := GetInput("input.txt")
	//fmt.Println(nums)

	// partition the whole range
	numSize := len(nums)
	SECTIONS := 6

	// ready the map
	start := 0
	sectionSize := numSize / SECTIONS
	for i := range SECTIONS {

		if i < SECTIONS-1 {
			wg.Add(1)
			go Parser(start, start+sectionSize, nums)
		} else {
			wg.Add(1)
			go Parser(start, numSize, nums)
		}

		start += sectionSize
	}

	wg.Wait()

	// -------------part 1 top 3 -----------------
	//
	// var high, higher, highest int
	//
	// for k, count := range FinalRes {
	// 	if count >= FinalRes[highest] {
	// 		high = higher
	// 		higher = highest
	// 		highest = k
	// 	} else if count < FinalRes[highest] && count >= FinalRes[higher] {
	// 		high = higher
	// 		higher = k
	// 	} else if count < FinalRes[higher] && count >= FinalRes[high] {
	// 		high = k
	// 	}
	// }

	// --------------part 2  :: lowest 3 --------------

	low := 99999
	lower := 999999
	lowest := 9999999
	FinalRes[low] = 999999
	FinalRes[lower] = 99999
	FinalRes[lowest] = 9999

	for k, count := range FinalRes {
		if count <= FinalRes[lowest] {
			low = lower
			lower = lowest
			lowest = k
		} else if count > FinalRes[lowest] && count <= FinalRes[lower] {
			low = lower
			lower = k
		} else if count > FinalRes[lower] && count <= FinalRes[low] {
			low = k
		}
	}
	fmt.Println(lowest)
	fmt.Println(lower)
	fmt.Println(low)
	fmt.Println(low * lowest * lower)
}
