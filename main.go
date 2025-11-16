/*
* Author: Zachary Fowler
* Version: 1.0.0
* Date: 2025-11-12
* This file calculates the length, width, and height of a cube
 */

package main

// import math package to cuberoot 
import (
	"fmt"
	"math"
)

func main() {
	// Assign given number to variable 
	var volume float64 = 1000

	// INPUT - None

	// PROCESS
	// math
	var sidelength float64 = math.Cbrt(volume) 

	// OUTPUT
	fmt.Println("The length and width and height of a cube with a volume of 1000 mm³ is", sidelength, "mm")

	fmt.Println("\nDone.")
}