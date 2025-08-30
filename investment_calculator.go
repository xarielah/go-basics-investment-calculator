package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate = 2.5
	var investmentAmount float64
	var years float64
	var expectedReturnRate float64

	fmt.Print("Enter Investment Amount: ")
	fmt.Scan(&investmentAmount)

	fmt.Print("Enter Years: ")
	fmt.Scan(&years)

	fmt.Print("Enter Expected Return Rate: ")
	fmt.Scan(&expectedReturnRate)

	futureValue := investmentAmount * math.Pow((1+(expectedReturnRate/100)), years)
	futureRealValue := futureValue / math.Pow((1+(inflationRate/100)), years)

	fmt.Println("Future Value of Investment:", futureValue)
	fmt.Println("Future Real Value of Investment:", futureRealValue)
}
