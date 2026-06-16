	package main

	import (
		"bufio"
		"fmt"
		"os"
		"strconv"
		"strings"
	)

	func inputString(prompt string) string {

		reader := bufio.NewReader(os.Stdin)

		fmt.Print(prompt)

		text, _ := reader.ReadString('\n')

		return strings.TrimSpace(text)
	}

	func inputInt(prompt string) int {

		for {

			input := inputString(prompt)

			number, err := strconv.Atoi(input)

			if err != nil {
				fmt.Println("Input harus angka.")
				continue
			}

			return number
		}
	}

	func inputFormality(prompt string) int {

		for {

			value := inputInt(prompt)

			if value >= 1 && value <= 5 {
				return value
			}

			fmt.Println("Formalitas harus 1-5.")
		}
	}

	func containsCategory(category string) bool {

		for _, c := range categories {

			if strings.EqualFold(c, category) {
				return true
			}
		}

		return false
	}

	func isValidWeather(weather string) bool {

		weather = strings.ToLower(weather)

		return weather == "panas" ||
			weather == "hujan" ||
			weather == "semua"
	}