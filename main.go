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

	// Load data dari file txt
	loadData()

	fmt.Println("===================================")
	fmt.Println("      OOTD PLANNER SYSTEM")
	fmt.Println("===================================")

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
			editClothing()

		case "4":
			deleteClothing()

		case "5":
			manageCategory()

		case "6":
			menuSearchByColor()

		case "7":
			menuSearchByCategory()

		case "8":
			menuSelectionSort()

		case "9":
			menuInsertionSort()

		case "10":
			menuGenerateOutfits()

		case "11":
			menuRecommendation()

		case "0":

			fmt.Println("\nMenyimpan data...")

			saveData()

			fmt.Println("Terima kasih telah menggunakan OOTD Planner.")
			return

		default:
			fmt.Println("Pilihan tidak valid.")
		}

		pause()
	}
}