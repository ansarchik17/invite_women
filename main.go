package main

import "fmt"

func main() {
	fmt.Println(inviteMoreWomen([]int{-1, 1, -1, 1, 1}))
}

func inviteMoreWomen(L []int) bool {
	numberMen := 0
	numberWomen := 0
	for i := 0; i < len(L); i++ {
		if L[i] == 1 {
			numberMen++
		} else if L[i] == -1 {
			numberWomen++
		}
	}
	if numberMen > numberWomen {
		return true
	} else {
		return false
	}
}
