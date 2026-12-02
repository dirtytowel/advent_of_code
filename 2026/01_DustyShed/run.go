// fuck you max
package main

import (
	"strconv"
	"fmt"
	"os"
	"bufio"
	"log"
	"math"
)

type pair struct {
	count int
	val string
}

func main() {

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)
	counts := map[string]int{}
	for scanner.Scan() {
		line := scanner.Text()
		counts[line] = counts [line] + 1
	}

	var top, bottom [3]pair
	for i := range bottom {
		bottom[i].count = math.MaxInt
	}

	for val, count := range counts {
		p := pair{count, val}
		for i := range top {
			if p.count > top[i].count {
				top[i], p = p, top[i]
			}
		}
		p = pair{count, val}
		for i := range bottom {
			if p.count < bottom[i].count {
				bottom[i], p = p, bottom[i]
		  }
	  }
  }
	out := 1
	for i := range top {
		n, _ := strconv.Atoi(top[i].val)
		out *= n
	}
	fmt.Println(out)

	out = 1
	for i := range bottom {
		n, _ := strconv.Atoi(bottom[i].val)
		out *= n
	}
	fmt.Println(out)

}
