package main

import (
	"bufio"
	"fmt"
	"os"
)

func printClothingTable(items []Clothing) {

	if len(items) == 0 {
		fmt.Println("Tidak ada data pakaian.")
		return
	}

	fmt.Println("\n====================================================================================================")
	fmt.Printf("%-4s %-20s %-15s %-12s %-12s %-12s %-25s\n",
		"ID", "Nama", "Kategori", "Warna", "Formal", "Cuaca", "Deskripsi")
	fmt.Println("====================================================================================================")

	for _, c := range items {

		fmt.Printf("%-4d %-20s %-15s %-12s %-12d %-12s %-25s\n",
			c.ID,
			c.Name,
			c.Category,
			c.Color,
			c.Formality,
			c.WeatherFit,
			c.Description,
		)
	}

	fmt.Println("====================================================================================================")
}

func printMainMenu() {

	fmt.Println("\n===================================")
	fmt.Println("        OOTD PLANNER SYSTEM")
	fmt.Println("===================================")
	fmt.Println("1.  Lihat Semua Pakaian")
	fmt.Println("2.  Tambah Pakaian")
	fmt.Println("3.  Edit Pakaian")
	fmt.Println("4.  Hapus Pakaian")
	fmt.Println("5.  Kelola Kategori")
	fmt.Println("6.  Cari Berdasarkan Warna")
	fmt.Println("7.  Cari Berdasarkan Kategori")
	fmt.Println("8.  Selection Sort Formalitas")
	fmt.Println("9.  Insertion Sort Formalitas")
	fmt.Println("10. Cari Kombinasi Outfit")
	fmt.Println("11. Rekomendasi Outfit")
	fmt.Println("0.  Keluar")
	fmt.Println("===================================")
	fmt.Print("Pilih menu: ")
}

func pause() {

	fmt.Print("\nTekan Enter untuk melanjutkan...")
	bufio.NewReader(os.Stdin).ReadString('\n')
}