package main

import (
	"fmt"
	"os"
)

// The waypoints appear in a repeating pattern of six colors:
// red (r)
// orange (o)
// yellow (y)
// green (g)
// blue (b)
// violet (v)

// The robot starts at a red waypoint. So
// the first few waypoints look like this:
// roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv

// program: obbvb
// roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
// ^ initial robot position
//
// roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
//  ^ robot travels distance 1 to next orange waypoint
//
// roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
//     ^ robot travels distance 3 to next blue waypoint
//
// roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
//           ^ robot travels distance 6 to next blue waypoint
//
// roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
//            ^ robot travels distance 1 to next violet waypoint
//
// roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
//                 ^ robot travels distance 5 to next blue waypoint
//
// After these instructions, the robot has traveled a total distance of 16.

// A robot with program roygbv would travel a total distance of 11.
// A robot with program vbgyor would travel a total distance of 30.
// A robot with program vvvvvv would travel a total distance of 35.

var waypoints []rune = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func main() {
	if len(os.Args) < 2 {
		println("supply a program like 'roygbv'")
		os.Exit(1)
	}
	program := os.Args[1]
	println(program)

	i := 0
	totalSteps := 0
	for _, c := range program {
		currIdx, steps := nextWaypoint(i, c)
		fmt.Printf("currIdx: %d | steps: %d, waypoint: %c\n", currIdx, steps, waypoints[currIdx])
		totalSteps += steps
		i = currIdx
	}
	fmt.Printf("totalSteps: %d\n", totalSteps)
}

func nextWaypoint(currIdx int, nextPoint rune) (int, int) {
	if currIdx >= len(waypoints) || currIdx < 0 {
		println("currIdx out of range")
		os.Exit(2)
	}

	steps := 0
	// Guard against the next waypoint being the current waypoint
	if waypoints[currIdx] == nextPoint {
		currIdx = (currIdx + 1) % len(waypoints) // truncate back to idx 0 if necessary
		steps++
	}

	i := currIdx
	for ; waypoints[i] != nextPoint; i = (i + 1) % len(waypoints) {
		steps++
	}
	return i, steps
}
