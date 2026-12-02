package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	fileName := "input.txt"
	ctx, err := os.Open(fileName)
	check(err)
	defer ctx.Close()

	var frequency = make(map[int]int)
	scanner := bufio.NewScanner(ctx)
	for scanner.Scan() {
		line := scanner.Text()
		number, err := strconv.Atoi(line)
		check(err)
		//--- Aumento la frequenza di uno
		frequency[number] += 1
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// Copio tutti gli id della mappa in una slice
	ids := make([]int, 0, len(frequency))
	for id := range frequency {
		ids = append(ids, id)
	}

	// ordino per frequeza decresente
	sort.Slice(ids, func(i, j int) bool {
		return frequency[ids[i]] > frequency[ids[j]]
	})

	// recupero solo i primi 3
	top := ids[:3]
	log.Println(top)

	// li moltiplico
	multiply := 1
	for _, id := range top {
		multiply *= id
	}

	fmt.Println("Il risultato e': ", multiply)
}
