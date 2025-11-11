package main

import "fmt"

func main() {
	const usdToEur = 0.86
	const usdToRub = 80.95

	eurToRub := usdToRub / usdToEur

	fmt.Println("1 euro =", eurToRub, "рублей")
}
