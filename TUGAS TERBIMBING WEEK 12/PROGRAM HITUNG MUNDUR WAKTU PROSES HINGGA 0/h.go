package main

import "fmt"

func main() {
	var sisaDetik int

	fmt.Print("Masukkan waktu proses (dalam detik): ")
	fmt.Scan(&sisaDetik)

	if sisaDetik < 0 {
		fmt.Print("Error: waktu tidak valid")
	} else if sisaDetik == 0 {
		fmt.Println("Proses selesai.")
	} else {
		for sisaDetik > 0 {
			fmt.Printf("Sisa waktu: %d detik\n", sisaDetik)
			sisaDetik--
			if sisaDetik == 0 {
				fmt.Println("Proses selesai.")
			}

		}
	}
}
