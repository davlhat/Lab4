package main

import (
    "fmt"
    "math"
    "math/rand"
    "sync"
    "time"
)

func main() {
    var size int
    fmt.Print("Ievadiet masīva garumu (≥10): ")
    fmt.Scan(&size)

    if size < 10 {
        fmt.Println("Kļūda: masīva garumam jābūt vismaz 10.")
        return
    }

    var useRandom string
    fmt.Print("Vai aizpildīt masīvu ar nejaušiem skaitļiem? (j/n): ")
    fmt.Scan(&useRandom)

    arr := make([]int, size)
    if useRandom == "j" {
        rand.Seed(time.Now().UnixNano())
        for i := range arr {
            arr[i] = rand.Intn(100)
        }
    } else {
        fmt.Println("Ievadiet masīva elementus:")
        for i := range arr {
            fmt.Scan(&arr[i])
        }
    }

    N := int(math.Floor(math.Sqrt(float64(size))))
    if N < 4 {
        N = 4
    }

    chunkSize := (size + N - 1) / N // sadalīt vienmērīgi
    var wg sync.WaitGroup
    sortedChunks := make([][]int, N)

    for i := 0; i < N; i++ {
        start := i * chunkSize
        end := (i + 1) * chunkSize
        if end > size {
            end = size
        }
        sub := make([]int, end-start)
        copy(sub, arr[start:end])

        wg.Add(1)
        go func(index int, data []int) {
            defer wg.Done()
            fmt.Printf("Gorutīna %d - pirms kārtošanas: %v\n", index, data)
            bubbleSort(data)
            fmt.Printf("Gorutīna %d - pēc kārtošanas: %v\n", index, data)
            sortedChunks[index] = data
        }(i, sub)
    }

    wg.Wait()

    // Apvienot sakārtotās daļas
    result := mergeSortedChunks(sortedChunks)
    fmt.Println("Galīgais sakārtotais masīvs:", result)
}

// Vienkārša Bubble Sort funkcija
func bubbleSort(arr []int) {
    n := len(arr)
    for i := 0; i < n-1; i++ {
        for j := 0; j < n-i-1; j++ {
            if arr[j] > arr[j+1] {
                arr[j], arr[j+1] = arr[j+1], arr[j]
            }
        }
    }
}

// Apvieno vairākus sakārtotus masīvus vienā
func mergeSortedChunks(chunks [][]int) []int {
    result := []int{}
    indices := make([]int, len(chunks))

    for {
        minIndex := -1
        minValue := math.MaxInt
        for i := range chunks {
            if indices[i] < len(chunks[i]) {
                val := chunks[i][indices[i]]
                if val < minValue {
                    minValue = val
                    minIndex = i
                }
            }
        }
        if minIndex == -1 {
            break
        }
        result = append(result, minValue)
        indices[minIndex]++
    }
    return result
}
