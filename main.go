package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 {
		return nil
	}
	slice := make([]int, size)
	seed := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < size; i++ {
		slice[i] = seed.Int()
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, j := range data {
		if j > max {
			max = j
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	var wg sync.WaitGroup
	maxSlice := make([]int, CHUNKS)
	step := len(data) / CHUNKS
	remainder := len(data) % CHUNKS
	counter := 0

	for i := 0; i < CHUNKS; i++ {
		start := i*step + counter
		end := start + step

		if i < remainder {
			end++
			counter++
		}
		currentSlice := data[start:end]

		wg.Add(1)
		go func(slice []int, i int) {
			defer wg.Done()
			max := maximum(slice)
			maxSlice[i] = max
		}(currentSlice, i)
	}
	wg.Wait()
	return maximum(maxSlice)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	slice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(slice)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(slice)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
