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

// / Recupera i primi 3 elementi di una lista e li moltiplica
func multiplyTopThree(ids []int) int {
	top := ids[:3]

	multply := 1
	for _, id := range top {
		multply *= id
	}

	return multply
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
		// Salvo il numero come chiave
		number, err := strconv.Atoi(line)
		check(err)
		// Aumento la frequenza di uno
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

	fmt.Println("Risultato puzzle 1: ", multiplyTopThree(ids))

	// Ordino in ordine crescente
	sort.Slice(ids, func(i, j int) bool {
		return frequency[ids[i]] < frequency[ids[j]]
	})

	multiplyTopThree(ids)

	fmt.Println("Risultato puzzle 2: ", multiplyTopThree(ids))

}
