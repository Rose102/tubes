package main

import "fmt"

func selectionSortByFormality(items []Clothing) []Clothing {

	result := make([]Clothing, len(items))
	copy(result, items)

	n := len(result)

	for i := 0; i < n-1; i++ {

		minIdx := i

		for j := i + 1; j < n; j++ {

			if result[j].Formality < result[minIdx].Formality {
				minIdx = j
			}
		}

		result[i], result[minIdx] =
			result[minIdx], result[i]
	}

	return result
}

func insertionSortByFormality(items []Clothing) []Clothing {

	result := make([]Clothing, len(items))
	copy(result, items)

	n := len(result)

	for i := 1; i < n; i++ {

		key := result[i]

		j := i - 1

		for j >= 0 &&
			result[j].Formality > key.Formality {

			result[j+1] = result[j]
			j--
		}

		result[j+1] = key
	}

	return result
}

func menuSelectionSort() {

	fmt.Println("\n=== SELECTION SORT BERDASARKAN FORMALITAS ===")

	if len(clothings) == 0 {
		fmt.Println("Data pakaian kosong.")
		return
	}

	sortedItems :=
		selectionSortByFormality(clothings)

	printClothingTable(sortedItems)
}

func menuInsertionSort() {

	fmt.Println("\n=== INSERTION SORT BERDASARKAN FORMALITAS ===")

	if len(clothings) == 0 {
		fmt.Println("Data pakaian kosong.")
		return
	}

	sortedItems :=
		insertionSortByFormality(clothings)

	printClothingTable(sortedItems)
}