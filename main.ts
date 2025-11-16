/**
 * @author: Zachary Fowler
 * @version: 1.0.0
 * @date: 2025-11-12
 * @fileoverview: This file calculates the length, width, and height of a cube
*/
// Assign given number to variable
let volume: number = 1000;

// INPUT - None

// PROCESS
let sidelength: number = Math.cbrt(volume);

// OUTPUT
console.log("The length and width and height of a cube with a volume of 1000 mm³ is " + sidelength + " mm")

console.log("\nDone.");
