package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

/*
 * Complete the 'countResponseTimeRegressions' function below.
 *
 * The function is expected to return an INTEGER.
 * The function accepts INTEGER_ARRAY responseTimes as parameter.
 */

func countResponseTimeRegressions(responseTimes []int32) int32 {
	// Ini
	count := int32(0) // Count
	total := len(responseTimes)

	if total > 1 {
		// Write your code here
		// Variable
		// Value := responseTimes

		sum := float64(responseTimes[0])
		ave := sum

		// Process
		// Recept value
		for i := 1; i < total; i++ {
			val := float64(responseTimes[i])

			if val > ave {
				count++
			}

			sum = sum + val
			ave = sum / float64(i+1)
		}
	}

	return count
}

func main() {
	reader := bufio.NewReaderSize(os.Stdin, 16*1024*1024)

	responseTimesCount, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)

	var responseTimes []int32

	for i := 0; i < int(responseTimesCount); i++ {
		responseTimesItemTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
		checkError(err)
		responseTimesItem := int32(responseTimesItemTemp)
		responseTimes = append(responseTimes, responseTimesItem)
	}

	result := countResponseTimeRegressions(responseTimes)

	fmt.Printf("%d\n", result)
}

func readLine(reader *bufio.Reader) string {
	str, _, err := reader.ReadLine()
	if err == io.EOF {
		return ""
	}

	return strings.TrimRight(string(str), "\r\n")
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
