package main

import (
    "fmt"
    "strconv"
    "strings"
    "bufio"
	"os"
	"log"
	"time"
)

// Timer struct to track function call stats
type FunctionTimer struct {
	name      string
	callCount int
	totalTime time.Duration
}

// Global map to store timers for different functions
var timers = make(map[string]*FunctionTimer)

// Helper function to time a function call
func timeFunction(name string, start time.Time) {
	elapsed := time.Since(start)
	
	// Get or create timer for this function
	if timers[name] == nil {
		timers[name] = &FunctionTimer{name: name}
	}
	
	// Update stats
	timers[name].callCount++
	timers[name].totalTime += elapsed
}

func printTimingReport() {
	for _, timer := range timers {
		totalSec := timer.totalTime.Seconds()
		avgSec := totalSec / float64(timer.callCount)
		log.Printf("%s: %d calls, %.4fs total, %.6fs avg",
			timer.name, timer.callCount, totalSec, avgSec)
	}
}

type SantasSafe struct {
	currentIndex int
	numInts int
} 

func NewSantasSafe(startingIndex int, numInts int) (*SantasSafe, error) {
	if startingIndex > numInts || startingIndex < 0 {
		return nil, fmt.Errorf("starting index must be greater than 0 and less than num_ints")
	}

	// log.Printf("Starting index is %d, num of ints is %d", startingIndex, numInts)

	return &SantasSafe{
		currentIndex: startingIndex,
		numInts: numInts + 1,
	}, nil
}

func (s *SantasSafe) Add(val string) (int, error) {
	defer timeFunction("Add", time.Now())
	
	val = strings.TrimSpace(val)

	num, err := numberify(val)
	if err != nil {
		return 0, err
	}

	s.currentIndex = (s.currentIndex + num) % s.numInts

	if s.currentIndex < 0 {
		s.currentIndex += s.numInts
	}

	// log.Printf("The dial is rotated %s to point at %d", val, s.currentIndex)

	return s.currentIndex, nil
}

func numberify(val string) (int, error) {
	
	defer timeFunction("numberify", time.Now())
	
	if len(val) == 0 {
		return 0, fmt.Errorf("value cannot be empty")
	}

	direction := strings.ToLower(val)[0]
	numStr := val[1:]

	num, err := strconv.Atoi(numStr)

    if err != nil {
        return 0, fmt.Errorf("invalid number in value: %s", val)
    }

    switch direction {
    case 'r':
        return num, nil
    case 'l':
        return -num, nil
    default:
        return 0, fmt.Errorf("the combo starts with %c, not 'l' or 'r'", direction)
    }
}

func main() {
	mainStart := time.Now()
	
	// Configure logging to remove timestamps for cleaner output
	log.SetFlags(0)

    safe, err := NewSantasSafe(50, 99)

	if err != nil {
		fmt.Println("Error creating safe:", err)
        return
	}

	file, err := os.Open("day1/input.txt")

	if err != nil {
        fmt.Println("Error opening file:", err)
        return
    }

	defer file.Close()  
	scanner := bufio.NewScanner(file)

	num_of_zeros := 0

	for scanner.Scan() {
		line := scanner.Text()
		place, err := safe.Add(line)
		if err != nil {
			fmt.Println("Error adding from file", err)
			return
		}
		if place == 0 {
			num_of_zeros++
		}
	}

	fmt.Println(num_of_zeros)
	
	// Print total main execution time
	log.Printf("main took %.4f seconds", time.Since(mainStart).Seconds())

	// Print timing report at the end
	printTimingReport()
	
}
