package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"lab06/contex"
	"lab06/strategy"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	deliveryContex := &contex.DeliveryContext{}

	fmt.Printf("Choise type of delivety:\n1 - Standart\n2 - Express\n3 - International\n4 - Night\n")
	choise, _ := reader.ReadString('\n')
	choise = choise[:len(choise)-1]

	switch choise {
	case "1":
		deliveryContex.SetShippingStrategy(strategy.StandartShippingStrategy{})
	case "2":
		deliveryContex.SetShippingStrategy(strategy.ExpressShippingStrategy{})
	case "3":
		deliveryContex.SetShippingStrategy(strategy.InternationalShippinStrategy{})
	case "4":
		deliveryContex.SetShippingStrategy(strategy.NightShippingStrategy{})
	default:
		fmt.Print("Uncorrect choise :(")
		return
	}

	fmt.Println("Enter weight of your package (kg):")
	weightStr, _ := reader.ReadString('\n')
	weightStr = weightStr[:len(weightStr)-1]
	weight, err := strconv.ParseFloat(weightStr, 64)
	if err != nil {
		fmt.Println("Uncorrect weight")
		return
	}

	fmt.Println("Enter distance of your package delivery (km):")
	distanceStr, _ := reader.ReadString('\n')
	distanceStr = distanceStr[:len(distanceStr)-1]
	distance, err := strconv.ParseFloat(distanceStr, 64)
	if err != nil {
		fmt.Println("Uncorrect distance")
		return
	}

	cost, err := deliveryContex.CalculateCost(weight, distance)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	fmt.Printf("Cost of devivery: %.2f\n", cost)
}
