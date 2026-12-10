package main

import "fmt"

func main() {
	var setoran, saldo, target, hari int

	fmt.Print("Masukkan target tabungan: ")
	fmt.Scan(&target)
	fmt.Print("Masukkan jumlah setoran: ")
	fmt.Scan(&setoran)

	saldo = 0

	if setoran <= 0 {
		fmt.Println("Error: setoran harian harus lebih dari 0")
	} else if target <= 0 {
		fmt.Println("Target tercapai dalam 0 hari | Saldo akhir: Rp0")
	} else {
		for saldo < target {
			saldo += setoran
			hari++
		}
		fmt.Printf("Target tercapai dalam %d hari | Saldo akhir: Rp%d", hari, saldo)
	}
}
