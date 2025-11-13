/*
 * @author Marko Skorupan
 * @version 1.0.0
 * @date 2025-11-12
 * @fileoverview "Program to calculate area of a circle"
 */

package main

import "fmt"
import "math"

func main(){
//Set the constants
const volume float64 = 1000

//INPUT - none

//PROCESS
//calculate the side length
side := math.Pow(volume, (1.0/3.0)) 

// Round to the nearest whole number
roundedSide := math.Round(side)

//OUTPUT

//display the result
fmt.Print("The length and width and height of a cube with a volume of ", volume, " mm³ is ", roundedSide,"mm")

fmt.Println ("\nDone.")
}
