package main

import "fmt"

func generateOutfits(
	filterFormality int,
	filterWeather string,
) []Outfit {

	var outfits []Outfit

	var atasan []Clothing
	var bawahan []Clothing
	var alasKaki []Clothing
	var aksesoris []Clothing

	for _, c := range clothings {

		if filterWeather != "" &&
			c.WeatherFit != "semua" &&
			c.WeatherFit != filterWeather {
			continue
		}

		switch c.Category {

		case "Atasan":
			atasan = append(atasan, c)

		case "Bawahan":
			bawahan = append(bawahan, c)

		case "Alas Kaki":
			alasKaki = append(alasKaki, c)

		case "Aksesoris":
			aksesoris = append(aksesoris, c)
		}
	}

	if len(atasan) == 0 ||
		len(bawahan) == 0 ||
		len(alasKaki) == 0 {
		return outfits
	}

	for _, a := range atasan {

		for _, b := range bawahan {

			for _, k := range alasKaki {

				score :=
					abs(a.Formality-filterFormality) +
						abs(b.Formality-filterFormality) +
						abs(k.Formality-filterFormality)

				var acc Clothing

				if len(aksesoris) > 0 {
					acc = aksesoris[0]

					score += abs(
						acc.Formality-filterFormality,
					)
				}

				outfit := Outfit{
					Atasan:    a,
					Bawahan:   b,
					AlasKaki:  k,
					Aksesoris: acc,
					Score:     score,
				}

				outfits = append(outfits, outfit)
			}
		}
	}

	return outfits
}

func getRecommendation(condition string) []Outfit {

	targetFormality := 2
	weather := "semua"

	switch condition {

	case "formal":
		targetFormality = 5

	case "semi-formal":
		targetFormality = 3

	case "santai":
		targetFormality = 1

	case "hujan":
		targetFormality = 2
		weather = "hujan"

	case "panas":
		targetFormality = 2
		weather = "panas"
	}

	outfits :=
		generateOutfits(
			targetFormality,
			weather,
		)

	if len(outfits) == 0 {
		return nil
	}

	bestIndex := 0

	for i := 1; i < len(outfits); i++ {

		if outfits[i].Score <
			outfits[bestIndex].Score {

			bestIndex = i
		}
	}

	return []Outfit{
		outfits[bestIndex],
	}
}

func menuGenerateOutfits() {

	fmt.Println("\n=== GENERATE KOMBINASI OUTFIT ===")

	formality :=
		inputInt("Target formalitas (1-5): ")

	weather :=
		inputString(
			"Cuaca (panas/hujan/semua): ",
		)

	outfits :=
		generateOutfits(
			formality,
			weather,
		)

	if len(outfits) == 0 {

		fmt.Println("Tidak ada kombinasi outfit.")
		return
	}

	fmt.Printf(
		"\nDitemukan %d kombinasi outfit\n",
		len(outfits),
	)

	for i, o := range outfits {

		fmt.Printf("\n=== Outfit %d ===\n", i+1)

		fmt.Println("Atasan    :", o.Atasan.Name)
		fmt.Println("Bawahan   :", o.Bawahan.Name)
		fmt.Println("Alas Kaki :", o.AlasKaki.Name)

		if o.Aksesoris.Name != "" {
			fmt.Println(
				"Aksesoris :",
				o.Aksesoris.Name,
			)
		}

		fmt.Println("Score     :", o.Score)
	}
}

func menuRecommendation() {

	fmt.Println("\n=== REKOMENDASI OUTFIT ===")

	fmt.Println("Pilihan kondisi:")
	fmt.Println("1. formal")
	fmt.Println("2. semi-formal")
	fmt.Println("3. santai")
	fmt.Println("4. panas")
	fmt.Println("5. hujan")

	condition :=
		inputString("Masukkan kondisi: ")

	results :=
		getRecommendation(condition)

	if len(results) == 0 {

		fmt.Println(
			"Tidak ditemukan rekomendasi.",
		)
		return
	}

	best := results[0]

	fmt.Println("\n=== REKOMENDASI TERBAIK ===")

	fmt.Println("Atasan    :", best.Atasan.Name)
	fmt.Println("Bawahan   :", best.Bawahan.Name)
	fmt.Println("Alas Kaki :", best.AlasKaki.Name)

	if best.Aksesoris.Name != "" {
		fmt.Println(
			"Aksesoris :",
			best.Aksesoris.Name,
		)
	}

	fmt.Println("Score     :", best.Score)
}