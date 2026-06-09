package main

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

		// ATASAN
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

		// BAWAHAN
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
			Name:        "Celana Pendek",
			Category:    "Bawahan",
			Color:       "Hitam",
			Formality:   1,
			WeatherFit:  "panas",
			Description: "Celana pendek santai",
		},

		// ALAS KAKI
		{
			ID:          7,
			Name:        "Sepatu Sneakers",
			Category:    "Alas Kaki",
			Color:       "Putih",
			Formality:   2,
			WeatherFit:  "semua",
			Description: "Sneakers kasual",
		},
		{
			ID:          8,
			Name:        "Pantofel Hitam",
			Category:    "Alas Kaki",
			Color:       "Hitam",
			Formality:   5,
			WeatherFit:  "semua",
			Description: "Sepatu formal",
		},
		{
			ID:          9,
			Name:        "Sandal",
			Category:    "Alas Kaki",
			Color:       "Coklat",
			Formality:   1,
			WeatherFit:  "panas",
			Description: "Sandal santai",
		},

		// AKSESORIS
		{
			ID:          10,
			Name:        "Jam Tangan",
			Category:    "Aksesoris",
			Color:       "Hitam",
			Formality:   3,
			WeatherFit:  "semua",
			Description: "Jam tangan kasual",
		},
		{
			ID:          11,
			Name:        "Dasi",
			Category:    "Aksesoris",
			Color:       "Merah",
			Formality:   5,
			WeatherFit:  "semua",
			Description: "Dasi formal",
		},
		{
			ID:          12,
			Name:        "Topi",
			Category:    "Aksesoris",
			Color:       "Hitam",
			Formality:   1,
			WeatherFit:  "panas",
			Description: "Topi santai",
		},

		// OUTER
		{
			ID:          13,
			Name:        "Jaket Hujan",
			Category:    "Outer",
			Color:       "Biru",
			Formality:   1,
			WeatherFit:  "hujan",
			Description: "Jaket anti air",
		},
		{
			ID:          14,
			Name:        "Blazer",
			Category:    "Outer",
			Color:       "Hitam",
			Formality:   5,
			WeatherFit:  "semua",
			Description: "Blazer formal",
		},

		// DRESS
		{
			ID:          15,
			Name:        "Dress Floral",
			Category:    "Dress",
			Color:       "Pink",
			Formality:   3,
			WeatherFit:  "semua",
			Description: "Dress kasual wanita",
		},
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