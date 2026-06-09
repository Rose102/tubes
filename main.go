package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Clothing struct {
	ID          int
	Name        string
	Category    string
	Color       string
	Formality   int
	WeatherFit  string
	Description string
}

type Outfit struct {
	Atasan    Clothing
	Bawahan   Clothing
	AlasKaki  Clothing
	Aksesoris Clothing
	Score     int
}

var clothings []Clothing
var categories []string
var nextID = 1

func main() {
	initSeedData()

	fmt.Println("OOTD Planner - Progress Awal")

	for {
		printMainMenu()

		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			printClothingTable(clothings)
		case "2":
			addClothing()
		case "3":
			deleteClothing()
		case "4":
			manageCategory()
		case "5":
			menuSearchByColor()
		case "6":
			menuSearchByCategory()
		case "7":
			menuSelectionSort()
		case "8":
			menuInsertionSort()
		case "9":
			menuGenerateOutfits()
		case "10":
			menuRecommendation()
		case "0":
			fmt.Println("Terima kasih!")
			return
		default:
			fmt.Println("Pilihan tidak valid")
		}
		pause()
	}
}