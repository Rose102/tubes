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
		text := inputString(prompt)

		num, err := strconv.Atoi(text)

		if err == nil {
			return num
		}

		fmt.Println("Input harus angka")
	}
}