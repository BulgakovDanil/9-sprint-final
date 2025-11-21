package main

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) ([]int, error) {

	var wg sync.WaitGroup
	var mu sync.Mutex

	if size <= 0 {
		return nil, fmt.Errorf("the size must be a positive number")
	}

	rnd := rand.New(rand.NewSource(time.Now().Unix()))
	data := make([]int, size)

	for i := 0; i < size; i++ {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			mu.Lock()
			defer mu.Unlock()

			num := rnd.Intn(size)

			data[index] = num

		}(i)
	}
	wg.Wait()
	return data, nil
}

// maximum returns the maximum number of elements.
func maximum(data []int) (int, error) {

	if len(data) == 0 {
		return 0, fmt.Errorf("an empty slice of data")
	}

	max := data[0]

	for _, num := range data {
		if num > max {
			max = num
		}
	}

	return max, nil
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) (int, error) {

	var wg sync.WaitGroup
	var mu sync.Mutex

	if len(data) == 0 {
		return 0, fmt.Errorf("an empty slice of data")
	}

	size := len(data) / CHUNKS
	slice := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * size
		end := start + size

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)
		go func(idx, s, e int) {
			defer wg.Done()

			max := data[s]
			for _, num := range data[s:e] {
				if num > max {
					max = num
				}
			}

			mu.Lock()
			slice[idx] = max
			mu.Unlock()

		}(i, start, end)
	}

	wg.Wait()

	max := slice[0]

	for _, num := range slice {
		if num > max {
			max = num
		}
	}

	return max, nil
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data, err := generateRandomElements(SIZE)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max, err := maximum(data)
	if err != nil {
		log.Fatal(err)
	}
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max, err = maxChunks(data)
	if err != nil {
		log.Fatal(err)
	}
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())
}
