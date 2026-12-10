package main

import "fmt"

func main() {
	var stok, jmlAmbil, total int

	fmt.Print("Masukkan stok awal: ")
	fmt.Scan(&stok)
	fmt.Print("Masukkan jumlah ambil: ")
	fmt.Scan(&jmlAmbil)

	if stok < 0 || jmlAmbil <= 0 {
		fmt.Println("Error: input stok atau jumlah pengambilan tidak valid.")
	} else {
		for stok >= jmlAmbil {
			stok = stok - jmlAmbil
			total = total + 1
		}
		fmt.Printf("Total pengambilan: %d kali | Sisa stok: %d", total, stok)
	}
}
