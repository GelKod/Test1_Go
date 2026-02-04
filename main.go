package main

import (
	"fmt"

	Tbank "exemple.com/TEST1/TBank"
	//"exemple.com/TEST1/car"
)

func main() {
	//car.Lern()
	s1 := make([]account, 0, 2) //s1{ , }
	s1 = append(s1, account{})  //s1{acc, }
	s2 := append(s1, account{}) //s2{acc,acc}

	acc := &s2[0]

	acc.value = 100                       //s2{acc(100), acc}
	fmt.Println(s1, cap(s1), s2, cap(s2)) //s1{acc(100)} s2{acc(100),acc}

	s1 = append(s2, account{}) //s1{acc(100),acc(100),acc, }
	acc.value += 100           //s1{acc(100),acc(100),acc, } s2{acc(200),acc}
	fmt.Println(s1, cap(s1), s2, cap(s2))

	a := make([]int32, 0)
	a = append(a, []int32{1, 2, 3}...)
	a = append(a, 4)

	fmt.Println(len(a), cap(a))

	b := make([]int64, 0)
	b = append(b, []int64{1, 2, 3}...)
	b = append(b, 4)

	fmt.Println(len(b), cap(b))

	gr := map[string]string{
		"😀": "123",
		"😍": "456",
		"🥶": "789",
	}
	for idx, item := range gr {
		fmt.Println(idx, item)
	}

	fmt.Println(gr)

	Tbank.TBank()
}

type account struct {
	value int
}
