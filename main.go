package main

import (
	"fmt"

	"5.3/datafile"
)

func main() {
	arr, count, err := datafile.GetFloats("data.txt")
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	var sum float64
	for i := 0; i < count; i++ {
		sum += arr[i]
	}

	avg := sum / float64(count)

	fmt.Printf("Количество дней: %d\n", count)
	fmt.Printf("Общий путь: %.2f км\n", sum)
	fmt.Printf("Средний путь: %.2f км\n", avg)
}
