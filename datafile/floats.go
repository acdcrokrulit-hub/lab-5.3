package datafile

import (
	"bufio"
	"errors"
	"os"
	"strconv"
)

const MAX = 100

func GetFloats(fileName string) ([MAX]float64, int, error) {
	var arr [MAX]float64
	file, err := os.Open(fileName)
	if err != nil {
		return arr, 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0

	for scanner.Scan() {
		if count >= MAX {
			return arr, count, errors.New("превышен MAX")
		}

		value, err := strconv.ParseFloat(scanner.Text(), 64)
		if err != nil || value < 0 {
			return arr, count, errors.New("строка не число или < 0")
		}

		arr[count] = value
		count++
	}

	if count == 0 {
		return arr, 0, errors.New("пустой файл")
	}

	return arr, count, nil
}
