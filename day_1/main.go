package main

import (
    "bufio"
    "fmt"
    "log"
    "os"
)

var counts map[string]int = make(map[string]int)

func main() {
	readLineByLine("data.txt", func(line string) { counts[line]++ } );
	max1, max2, max3 := 999, 999, 999;
	value1, value2, value3 := "", "", "";
	for key, count := range counts {
		if count < max1 {
			max3 = max2
			value3 = value2
			max2 = max1
			value2 = value1
			max1 = count
			value1 = key
		} else if count < max2 {
			max3 = max2
			value3 = value2
			max2 = count
			value2 = key
		} else if count < max3 {
			max3 = count
			value3 = key
		}
	}
	fmt.Printf("Top 3 most frequent lines:\n1. %s: %d\n2. %s: %d\n3. %s: %d\n", value1, max1, value2, max2, value3, max3)
}

func readLineByLine(filePath string, handler func(string)) {
    file, err := os.Open(filePath)
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        handler(scanner.Text())
    }

    if err := scanner.Err(); err != nil {
        log.Fatal(err)
    }
}
