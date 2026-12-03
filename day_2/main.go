package main

import (
    "bufio"
    "fmt"
    "log"
    "os"
)

var symbolDistances = map[rune] int {
    'r': 0,
    'o': 1,
    'y': 2,
    'g': 3,
    'b': 4,
    'v': 5,
}

var counts map[rune] int = make(map[rune]int)

func getPrevious(from rune) rune {
	switch from {
		case 'r' : return 'v'
		case 'o' : return 'r'
		case 'y' : return 'o'
		case 'g' : return 'y'
		case 'b' : return 'g'
		case 'v' : return 'b'
		default : panic("Invalid instruction given " + string(from))
	}
	panic("Invalid instruction given " + string(from))
	
}

func takeOptimalInstruction(instruction rune) rune {
		distance := 6
		for distance > 0 {
			if counts[instruction] > 0 {
				counts[instruction]--
				fmt.Printf("Taking instruction: %c. result = %d\n", instruction, counts[instruction])
				return instruction
			}
			instruction = getPrevious(instruction)
			distance--
		}
		panic("No instructions left to take")
}

func anyInstructionsLeft() bool {
	for _, count := range counts {
		if count > 0 {
			return true
		}
	}
	return false
}

func getDistanceToTravel(nextPosition rune, pathPosition rune) int {
		distanceToTravel :=  symbolDistances[nextPosition] - symbolDistances[pathPosition]
		if distanceToTravel <= 0 {
			distanceToTravel = 6 + distanceToTravel
		}
		return distanceToTravel
}

func greedyInstructionOptimization()int {
	pathPosition := 'r'
	totalDistance := 0
	for anyInstructionsLeft() {
		nextPosition := takeOptimalInstruction(pathPosition)
		distanceToTravel :=  getDistanceToTravel(nextPosition, pathPosition)
		pathPosition = nextPosition;
		totalDistance += distanceToTravel
	}
	return totalDistance
}

func main() {
	readLineByLine("data.txt", func(line string) { for _, c := range line { counts[c]++ } } );

	fmt.Printf("Total distance traveled: %d\n", greedyInstructionOptimization())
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
