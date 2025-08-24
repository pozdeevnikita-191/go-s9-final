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

var wg sync.WaitGroup

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}
	var result []int
	for i := 0; i < size; i++ {
		randNum := rand.Int()
		result = append(result, int(randNum))
	}
	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) <= 1 {
		return 0
	}
	count := 0
	for _, num := range data {
		if num > count {
			count = num
		}
	}
	return count
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
if len(data) == 0 {
		return 0
	}

	var sliseChunks [][]int
	lenChunk := len(data)/CHUNKS
	for i := 0; i < CHUNKS; i++ {
		start := i * lenChunk
		end := start + lenChunk
		if end > len(data) {
			end = len(data)
		}
		if start < len(data){
			sliseChunks = append(sliseChunks, data[start:end])
		}
	}

	var resultSlice []int
	var mu sync.Mutex
	for _, chanc := range sliseChunks {
		wg.Add(1)
		go func(chanc []int){
			defer wg.Done()
			max := maximum(chanc)
			mu.Lock()
			resultSlice = append(resultSlice, max)
			mu.Unlock()
		}(chanc)
	}
	wg.Wait()
	return maximum(resultSlice)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)
	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	timeStart := time.Now()
	max := maximum(data)
	timeEnd := time.Now()
	elapsed := timeEnd.Sub(timeStart)/time.Microsecond
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	timeStart = time.Now()
	max = maxChunks(data)
	timeEnd = time.Now()
	elapsed = timeEnd.Sub(timeStart)/time.Microsecond
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
