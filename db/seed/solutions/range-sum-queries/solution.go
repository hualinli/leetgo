package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n, q int
	if _, err := fmt.Fscan(in, &n, &q); err != nil {
		return
	}
	pref := make([]int64, n+1)
	for i := 1; i <= n; i++ {
		var x int64
		fmt.Fscan(in, &x)
		pref[i] = pref[i-1] + x
	}
	for range q {
		var l, r int
		fmt.Fscan(in, &l, &r)
		fmt.Fprintln(out, pref[r+1]-pref[l])
	}
}
