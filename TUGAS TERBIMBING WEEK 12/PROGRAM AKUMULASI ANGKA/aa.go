package main

import "fmt"

func main() {
	var kelipatan, batasmax int

	fmt.Print("Masukkan angka kelipatan: ")
	fmt.Scan(&kelipatan)
	fmt.Print("Masukkan batas maksimum: ")
	fmt.Scan(&batasmax)

	if kelipatan <= 0 || batasmax < 0 {
		fmt.Println("Error: nilai kelipatan atau batas maksimum tidak valid")
	} else {
		suku := kelipatan
		total := 0
		banyakSuku := 0

		for total+suku <= batasmax {
			total += suku
			banyakSuku++
			suku += kelipatan
		}
		fmt.Printf("Total penjumlahan: %d | Banyak kelipatan: %d", total, banyakSuku)
	}
}
