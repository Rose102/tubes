package main

func initSeedData() {
	categories = []string{"Atasan", "Bawahan", "Alas Kaki", "Aksesoris", "Outer", "Dress"}

	seedClothings := []Clothing{
		{ID: 1, Name: "Kemeja Putih", Category: "Atasan", Color: "Putih", Formality: 4, WeatherFit: "semua", Description: "Kemeja kerja"},
		{ID: 2, Name: "Kaos Hitam", Category: "Atasan", Color: "Hitam", Formality: 1, WeatherFit: "panas", Description: "Kasual"},
		{ID: 3, Name: "Celana Jeans", Category: "Bawahan", Color: "Biru", Formality: 2, WeatherFit: "semua", Description: "Jeans regular"},
		{ID: 4, Name: "Sepatu Sneakers", Category: "Alas Kaki", Color: "Putih", Formality: 2, WeatherFit: "semua", Description: "Sneakers"},
		{ID: 5, Name: "Jaket Hujan", Category: "Outer", Color: "Biru", Formality: 1, WeatherFit: "hujan", Description: "Anti air"},
	}

	clothings = append(clothings, seedClothings...)
	nextID = len(clothings) + 1
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}