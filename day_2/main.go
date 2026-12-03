package main

import (
    "bufio"
    "fmt"
    "log"
    "os"
)

var symbolDistances = map[rune]int{
    'r': 0,
    'o': 1,
    'y': 2,
    'g': 3,
    'b': 4,
    'v': 5,
}	

func followProgram(input string) {
	pathPosition := 'r'
	totalDistance := 0
	for _, nextPosition := range input {
		distanceToTravel :=  symbolDistances[nextPosition] - symbolDistances[pathPosition]
		pathPosition = nextPosition;
		if distanceToTravel <= 0 {
			distanceToTravel = 6 + distanceToTravel
		}
		totalDistance += distanceToTravel
	}
	fmt.Printf("Total distance traveled: %d\n", totalDistance)
}

func main() {
	readLineByLine("data.txt", followProgram );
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
