package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func sol1() {

	// read the file
	bytes, err := os.ReadFile("data/1-input-test.txt")
	check(err)
	// approach1(bytes)
	approach2(bytes)

}

// Read byte by byte and assign to 2 diff list, sort them out then subtract it and return the result
// will require manual byte parsing
func approach1(bytes []byte) {
	var list1 []int
	var list2 []int

	var temp []byte
	first := true
	for _, val := range bytes {
		if val == ' ' || val == '\n' || val == '\t' {

			intVal, err := strconv.Atoi(string(temp))

			//ignore space characters processing
			if err != nil {
				continue
			}

			if first {
				list1 = append(list1, intVal)
			} else {
				list2 = append(list2, intVal)
			}
			first = !first
			temp = nil
		} else {
			temp = append(temp, val)
		}
	}

	// see if temp is still not nill then it might have some values with it store it as well
	if temp != nil {
		fmt.Println(string(temp))
		intVal, err := strconv.Atoi(string(temp))
		if err != nil {
			fmt.Println(err)
		}
		if first {
			list1 = append(list1, intVal)
		} else {
			list2 = append(list2, intVal)
			fmt.Println("appeneded")
		}

	}

	// fmt.Println(list1)
	// fmt.Println(list2)

	sort.Slice(list1, func(i, j int) bool {
		return list1[i] < list1[j]
	})

	sort.Slice(list2, func(i, j int) bool {
		return list2[i] < list2[j]
	})

	res := int64(0)

	fmt.Println("list1 len ", len(list1), "list2 len", len(list2))
	for i := range len(list1) {
		res += int64(math.Abs(float64(list1[i]) - float64(list2[i])))
	}

	fmt.Println(res)

	// so there might be a flaw here that last item is dependent on linebreak to be aded otherwise we dont' that last item
}

// convert bytes to string and then use string manipulation to set the lists
func approach2(bytes []byte) {
	data := string(bytes)

	var list1 []int
	var list2 []int

	_ = list1
	_ = list2

	for _, val := range strings.Split(data, "\n") {
		line := strings.Split(val, " ")
		fmt.Println("line", line)

		if len(line) < 2 {
			continue
		}

		int1, err := strconv.Atoi(line[0])
		if err == nil {
			list1 = append(list1, int1)

		}

		int2, err := strconv.Atoi(line[len(line)-1])

		if err == nil {
			list2 = append(list2, int2)

		}

	}

	sort.Slice(list1, func(i, j int) bool {
		return list1[i] < list1[j]
	})

	sort.Slice(list2, func(i, j int) bool {
		return list2[i] < list2[j]
	})

	res := int64(0)

	for i := range len(list1) {
		res += int64(math.Abs(float64(list1[i]) - float64(list2[i])))
	}

	fmt.Println(res)

}
