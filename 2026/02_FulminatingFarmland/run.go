package main

import (
	"fmt"
	"os"
	"log"
	"bufio"
)

func main() {

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	colors := []rune("roygbv")
	cur := 0
	out := 0

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanRunes)
	for scanner.Scan() {
		r := []rune(scanner.Text())[0]
		// remove new line from end of file I guess?
		if r == '\n' {
			continue
		}
		// fmt.Println(scanner.Text())
		n := 0
		for colors[cur] != r {
			cur = (cur +1) % len(colors)
			n++
			if n > len(colors) {
				log.Fatal(err)
			}
	  }
		if n == 0 {
			n = 6
		}
		fmt.Printf("%c -> %d\n", r, n)
		out += n
	}
	fmt.Println(out)
}
