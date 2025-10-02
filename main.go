package main

// func main() {

// 	input, err := os.ReadFile("./input.txt")
// 	check(err)

// 	// fmt.Println(string(input))

// 	var temp []byte
// 	var list1 []int
// 	var list2 []int
// 	active := 0

// 	for _, v := range input {
// 		if !(int32(v) == ' ' || int32(v) == '\n') {
// 			temp = append(temp, v)
// 		} else if len(temp) > 0 {
// 			intval, err := strconv.Atoi(string(temp))
// 			check(err)

// 			if active == 0 {
// 				list1 = append(list1, intval)
// 				active = 1
// 			} else {
// 				list2 = append(list2, intval)
// 				active = 0
// 			}
// 			// list = append(list, intval)
// 			temp = nil

// 		}

// 	}

// 	sort.Slice(list1, func(i, j int) bool {
// 		return list1[i] < list1[j]
// 	})

// 	sort.Slice(list2, func(i, j int) bool {
// 		return list2[i] < list2[j]
// 	})

// 	var res int64
// 	for i := range len(list1) {
// 		res += int64(math.Abs(float64(list1[i]) - float64(list2[i])))
// 	}
// 	fmt.Println(res)
// }

func main() {
	sol1()
}
