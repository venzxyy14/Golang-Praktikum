package main

import "fmt"

func main() {
	var jml, usia, total int

	fmt.Print("Masukkan jumlah pengunjung: ")
	fmt.Scan(&jml)

	for i := 1; i <= jml; i++ {
		fmt.Print("Masukkan usia: ")
		fmt.Scan(&usia)
		if usia <= 4 && usia >= 0 {
			fmt.Println("Gratis")
			total += 0
		} else if usia >= 5 && usia <= 17 {
			fmt.Println("Rp10.000")
			total += 10000
		} else if usia >= 18 && usia <= 59 {
			fmt.Println("Rp20.000")
			total += 20000
		} else {
			fmt.Println("Rp30.000")
			total += 30000
		}
	}

	fmt.Print("Total tarif tiket yang harus dibayar: ", total)
}
