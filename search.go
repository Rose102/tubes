package main

import (
	"fmt"
	"strings"
)

func searchByColor(color string) []Clothing {

	var results []Clothing

	for i := 0; i < len(clothings); i++ {

		if strings.EqualFold(clothings[i].Color, color) {
			results = append(results, clothings[i])
		}
	}

	return results
}

func searchByCategory(category string) []Clothing {

	if len(clothings) == 0 {
		return nil
	}

	items := make([]Clothing, len(clothings))
	copy(items, clothings)

	// Urutkan berdasarkan kategori terlebih dahulu
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {

			if strings.ToLower(items[i].Category) >
				strings.ToLower(items[j].Category) {

				items[i], items[j] = items[j], items[i]
			}
		}
	}

	low := 0
	high := len(items) - 1

	category = strings.ToLower(category)

	for low <= high {

		mid := (low + high) / 2

		currentCategory :=
			strings.ToLower(items[mid].Category)

		if currentCategory == category {

			var results []Clothing

			// cari ke kiri
			left := mid

			for left >= 0 &&
				strings.ToLower(items[left].Category) == category {

				left--
			}

			left++

			// cari ke kanan
			right := mid

			for right < len(items) &&
				strings.ToLower(items[right].Category) == category {

				right++
			}

			for i := left; i < right; i++ {
				results = append(results, items[i])
			}

			return results
		}

		if category < currentCategory {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	return nil
}

func menuSearchByColor() {

	fmt.Println("\n=== CARI BERDASARKAN WARNA ===")

	color := inputString("Masukkan warna: ")

	results := searchByColor(color)

	if len(results) == 0 {

		fmt.Println("Data tidak ditemukan.")
		return
	}

	fmt.Println("\nHasil Pencarian:")
	printClothingTable(results)
}

func menuSearchByCategory() {

	fmt.Println("\n=== CARI BERDASARKAN KATEGORI ===")

	fmt.Println("Daftar Kategori:")

	for _, category := range categories {
		fmt.Println("-", category)
	}

	category := inputString("\nMasukkan kategori: ")

	results := searchByCategory(category)

	if len(results) == 0 {

		fmt.Println("Data tidak ditemukan.")
		return
	}

	fmt.Println("\nHasil Pencarian:")
	printClothingTable(results)
}