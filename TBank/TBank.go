package Tbank

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func TBank() {
	in := bufio.NewReader(os.Stdin)

	var n, k int
	if _, err := fmt.Fscan(in, &n, &k); err != nil {
		return
	}

	gains := make([]int64, 0)

	for i := 0; i < n; i++ {
		var s string
		fmt.Fscan(in, &s)

		var place int64 = 1
		for j := len(s) - 1; j >= 0; j-- {
			d := int64(s[j] - '0')
			if d < 9 {
				gains = append(gains, (9-d)*place)
			}
			place *= 10
		}
	}

	sort.Slice(gains, func(i, j int) bool {
		return gains[i] > gains[j]
	})

	var result int64 = 0
	for i := 0; i < k && i < len(gains); i++ {
		result += gains[i]
	}

	fmt.Println(result)
}
