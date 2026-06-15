package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func initSeedData() {

	categories = []string{
		"Atasan",
		"Bawahan",
		"Alas Kaki",
		"Aksesoris",
		"Outer",
		"Dress",
	}

	seedClothings := []Clothing{
		{
			ID:          1,
			Name:        "Kemeja Putih",
			Category:    "Atasan",
			Color:       "Putih",
			Formality:   5,
			WeatherFit:  "semua",
			Description: "Kemeja formal kerja",
		},
		{
			ID:          2,
			Name:        "Kaos Hitam",
			Category:    "Atasan",
			Color:       "Hitam",
			Formality:   1,
			WeatherFit:  "panas",
			Description: "Kaos kasual harian",
		},
		{
			ID:          3,
			Name:        "Polo Shirt Navy",
			Category:    "Atasan",
			Color:       "Biru",
			Formality:   3,
			WeatherFit:  "semua",
			Description: "Polo shirt semi formal",
		},
		{
			ID:          4,
			Name:        "Celana Jeans",
			Category:    "Bawahan",
			Color:       "Biru",
			Formality:   2,
			WeatherFit:  "semua",
			Description: "Jeans regular fit",
		},
		{
			ID:          5,
			Name:        "Celana Chino",
			Category:    "Bawahan",
			Color:       "Cream",
			Formality:   4,
			WeatherFit:  "semua",
			Description: "Chino semi formal",
		},
		{
			ID:          6,
			Name:        "Sepatu Sneakers",
			Category:    "Alas Kaki",
			Color:       "Putih",
			Formality:   2,
			WeatherFit:  "semua",
			Description: "Sneakers kasual",
		},
	}

	clothings = append(clothings, seedClothings...)
	nextID = len(clothings) + 1
}

func saveData() {

	file, err := os.Create("data_pakaian.txt")

	if err != nil {
		fmt.Println("Gagal menyimpan data")
		return
	}

	defer file.Close()

	for _, c := range clothings {

		line := fmt.Sprintf(
			"%d|%s|%s|%s|%d|%s|%s\n",
			c.ID,
			c.Name,
			c.Category,
			c.Color,
			c.Formality,
			c.WeatherFit,
			c.Description,
		)

		file.WriteString(line)
	}
}

func loadData() {

	file, err := os.Open("data_pakaian.txt")

	if err != nil {

		initSeedData()
		saveData()
		return
	}

	defer file.Close()

	clothings = nil

	scanner := bufio.NewScanner(file)

	maxID := 0

	for scanner.Scan() {

		line := scanner.Text()

		data := strings.Split(line, "|")

		if len(data) != 7 {
			continue
		}

		id, _ := strconv.Atoi(data[0])

		formality, _ := strconv.Atoi(data[4])

		item := Clothing{
			ID:          id,
			Name:        data[1],
			Category:    data[2],
			Color:       data[3],
			Formality:   formality,
			WeatherFit:  data[5],
			Description: data[6],
		}

		clothings = append(clothings, item)

		if id > maxID {
			maxID = id
		}
	}

	nextID = maxID + 1

	categories = []string{
		"Atasan",
		"Bawahan",
		"Alas Kaki",
		"Aksesoris",
		"Outer",
		"Dress",
	}
}

func abs(x int) int {

	if x < 0 {
		return -x
	}

	return x
}