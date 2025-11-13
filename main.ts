/**
 * @author Marko Skorupan
 * @version 1.0.0
 * @date 2025-11-12
 * @fileoverview "Program to calculate side length of a cube with a volume of 1000³"
 */

//Set the constants
const volume: number = 1000;

//Input none

//Calculate the area
let side: number = volume ** (1/3);

side = Math.round(side);
//OUTPUT
//display the result
console.log("The length and width and height of a cube with a volume of ", + volume, "mm³ ", "is ", + side, "mm")

console.log("\nDone")
