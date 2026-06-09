package main

import (
	"bufio"
	"fmt"
	"os"
)

func printClothingTable(items []Clothing) {
	fmt.Println("ID | Nama | Kategori | Warna | Formalitas | Cuaca | Deskripsi")
	fmt.Println("------------------------------------------------------------")
	for _, c := range items {
		fmt.Printf("%d | %s | %s | %s | %d | %s | %s\n",
			c.ID, c.Name, c.Category, c.Color, c.Formality, c.WeatherFit, c.Description)
	}
}

func printMainMenu() {
	fmt.Println("=== OOTD PLANNER ===")
	fmt.Println("1. Lihat Semua Pakaian")
	fmt.Println("2. Tambah Pakaian")
	fmt.Println("3. Hapus Pakaian")
	fmt.Println("4. Kelola Kategori")
	fmt.Println("5. Cari Berdasarkan Warna")
	fmt.Println("6. Cari Berdasarkan Kategori")
	fmt.Println("7. Selection Sort")
	fmt.Println("8. Insertion Sort")
	fmt.Println("9. Cari Kombinasi Outfit")
	fmt.Println("10. Rekomendasi Outfit")
	fmt.Println("0. Keluar")
	fmt.Print("Pilih menu: ")
}

func pause() {
	fmt.Print("\nTekan Enter untuk lanjut...")
	bufio.NewReader(os.Stdin).ReadString('\n')
}