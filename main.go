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

	if size <= 0 {
		return nil
	}

	rnd := rand.New(rand.NewSource(time.Now().Unix()))
	data := make([]int, size)

	for i := 0; i < size; i++ {

		num := rnd.Intn(size)
		data[i] = num

	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {

	if len(data) == 0 {
		return 0
	}

	max := data[0]

	for _, num := range data {
		if num > max {
			max = num
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	var wg sync.WaitGroup

	if len(data) == 0 {
		return 0
	}

	size := len(data) / CHUNKS
	result := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * size
		end := start + size

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)
		go func(index int, slice []int) {
			defer wg.Done()
			result[index] = maximum(slice)
		}(i, data[start:end])

	}

	wg.Wait()

	max := maximum(result)

	return max
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())
}
