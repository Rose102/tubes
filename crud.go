package main

import (
	"fmt"
	"strings"
)

func addClothing() {

	fmt.Println("\n=== TAMBAH PAKAIAN ===")

	name := inputString("Nama pakaian: ")

	category := inputString("Kategori: ")

	if !containsCategory(category) {
		fmt.Println("Kategori tidak tersedia.")
		return
	}

	color := inputString("Warna: ")

	formality := inputFormality("Tingkat formalitas (1-5): ")

	weather := inputString(
		"Cocok untuk cuaca (panas/hujan/semua): ",
	)

	if !isValidWeather(weather) {
		fmt.Println("Cuaca tidak valid.")
		return
	}

	description := inputString("Deskripsi: ")

	newClothing := Clothing{
		ID:          nextID,
		Name:        name,
		Category:    category,
		Color:       color,
		Formality:   formality,
		WeatherFit:  weather,
		Description: description,
	}

	clothings = append(clothings, newClothing)

	nextID++

	saveData()

	fmt.Println("Pakaian berhasil ditambahkan.")
}

func editClothing() {

	fmt.Println("\n=== EDIT PAKAIAN ===")

	id := inputInt("Masukkan ID pakaian yang ingin diubah: ")

	for i := 0; i < len(clothings); i++ {

		if clothings[i].ID == id {

			fmt.Println("\nData ditemukan:")
			fmt.Printf("Nama Saat Ini      : %s\n", clothings[i].Name)
			fmt.Printf("Kategori Saat Ini  : %s\n", clothings[i].Category)
			fmt.Printf("Warna Saat Ini     : %s\n", clothings[i].Color)
			fmt.Printf("Formalitas Saat Ini: %d\n", clothings[i].Formality)
			fmt.Printf("Cuaca Saat Ini     : %s\n", clothings[i].WeatherFit)
			fmt.Printf("Deskripsi Saat Ini : %s\n", clothings[i].Description)

			fmt.Println("\nMasukkan data baru:")

			name := inputString("Nama: ")

			category := inputString("Kategori: ")

			if !containsCategory(category) {
				fmt.Println("Kategori tidak tersedia.")
				return
			}

			color := inputString("Warna: ")

			formality := inputFormality(
				"Formalitas (1-5): ",
			)

			weather := inputString(
				"Cuaca (panas/hujan/semua): ",
			)

			if !isValidWeather(weather) {
				fmt.Println("Cuaca tidak valid.")
				return
			}

			description := inputString("Deskripsi: ")

			clothings[i].Name = name
			clothings[i].Category = category
			clothings[i].Color = color
			clothings[i].Formality = formality
			clothings[i].WeatherFit = weather
			clothings[i].Description = description

			saveData()

			fmt.Println("Data berhasil diubah.")
			return
		}
	}

	fmt.Println("ID tidak ditemukan.")
}

func deleteClothing() {

	fmt.Println("\n=== HAPUS PAKAIAN ===")

	id := inputInt(
		"Masukkan ID pakaian yang ingin dihapus: ",
	)

	for i := 0; i < len(clothings); i++ {

		if clothings[i].ID == id {

			clothings = append(
				clothings[:i],
				clothings[i+1:]...,
			)

			saveData()

			fmt.Println("Pakaian berhasil dihapus.")
			return
		}
	}

	fmt.Println("ID tidak ditemukan.")
}

func addCategory() {

	fmt.Println("\n=== TAMBAH KATEGORI ===")

	name := inputString("Nama kategori: ")

	if name == "" {
		fmt.Println("Kategori tidak boleh kosong.")
		return
	}

	for _, c := range categories {

		if strings.EqualFold(c, name) {
			fmt.Println("Kategori sudah ada.")
			return
		}
	}

	categories = append(categories, name)

	fmt.Println("Kategori berhasil ditambahkan.")
}

func deleteCategory() {

	fmt.Println("\n=== HAPUS KATEGORI ===")

	name := inputString(
		"Nama kategori yang ingin dihapus: ",
	)

	for i := 0; i < len(categories); i++ {

		if strings.EqualFold(categories[i], name) {

			categories = append(
				categories[:i],
				categories[i+1:]...,
			)

			fmt.Println("Kategori berhasil dihapus.")
			return
		}
	}

	fmt.Println("Kategori tidak ditemukan.")
}

func showCategories() {

	fmt.Println("\n=== DAFTAR KATEGORI ===")

	if len(categories) == 0 {
		fmt.Println("Belum ada kategori.")
		return
	}

	for i, c := range categories {

		fmt.Printf("%d. %s\n", i+1, c)
	}
}

func manageCategory() {

	for {

		fmt.Println("\n=== KELOLA KATEGORI ===")
		fmt.Println("1. Lihat Kategori")
		fmt.Println("2. Tambah Kategori")
		fmt.Println("3. Hapus Kategori")
		fmt.Println("0. Kembali")

		choice := inputString("Pilih menu: ")

		switch choice {

		case "1":
			showCategories()

		case "2":
			addCategory()

		case "3":
			deleteCategory()

		case "0":
			return

		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}