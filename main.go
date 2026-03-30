// Нужно создать приложение, которое

// Принимает операцию (AVG - среднее, SUM - сумму, MED - медиану)
// Принимает неограниченное число чисел через запятую (2, 10, 9)
// Разбивает строку чисел по запятым и затем делает расчёт в зависимости от операции выводя результат
package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func transformationsMatch() string {
	for {
		var transformations string
		fmt.Printf("Введите операцияю которыю вы хотите сделать(AVG - среднее, SUM - сумму, MED - медиану): ")
		fmt.Scan(&transformations)
		transformationsLower := strings.ToLower(transformations)
		if transformationsLower == "avg" || transformationsLower == "sum" || transformationsLower == "med" {
			// fmt.Println(transformationsLower)
			return strings.ToLower(transformations)
		} else {
			fmt.Printf("Вы ввели неправильную операцию \"%v\", попробуйте ещё раз.\n", transformationsLower)
		}
	}
}

func getNumber() []float64 {
	for {
		var strNumber string
		fmt.Printf("В ведите числа которые нужно обработать через запятую без пробелов (2,10,9): ")
		fmt.Scan(&strNumber)
		resultEntering := strings.Split(strNumber, ",")
		resultNumber := []float64{}
		resultBool := true
		for _, number := range resultEntering {
			f, err := strconv.ParseFloat(number, 64) // 64 - точность (bitSize)
			if err != nil {
				fmt.Printf("Вы ввели не цифру, \"%v\"\n", number) // 123.45
				resultBool = false
				break
			}
			resultNumber = append(resultNumber, f)
		}
		if resultBool && len(resultNumber) != 1 {
			return resultNumber
		} else {
			fmt.Println("Вы ввели неправильные данные, попробуйте её раз")
		}

	}
}

func calculation(operation string, numbers []float64) float64 {
	var result float64
	switch operation {
	// AVG - среднее, SUM - сумму, MED - медиану
	case "avg":
		var sum float64
		num := len(numbers)
		for _, number := range numbers {
			sum += number
		}
		result = sum / float64(num)
	case "sum":
		var sum float64
		for _, number := range numbers {
			sum += number
		}
		result = sum
	default:
		sort.Float64s(numbers)
		n := len(numbers)

		if n%2 == 1 {
			// нечётное число элементов
			result = numbers[n/2]
		} else {
			// чётное число элементов
			mid1 := numbers[(n/2)-1]
			mid2 := numbers[n/2]
			result = (mid1 + mid2) / 2
		}
	}
	return result
}

func main() {
	operation := transformationsMatch()
	// fmt.Println(operation)

	numbers := getNumber()
	// fmt.Println(numbers)

	result := calculation(operation, numbers)
	fmt.Printf("Вы ввели %v, на основе этих цифр был расчитан %v который равен %.2f", numbers, operation, result)
}
