package main

import "fmt"

func main() {
	var pin int

	for {
		fmt.Print("Masukkan PIN: ")
		fmt.Scan(&pin)

		if pin == 123456 {
			fmt.Println("Akses diterima")
			break
		} else {
			fmt.Println("PIN salah, coba lagi!")
		}
	}
}
