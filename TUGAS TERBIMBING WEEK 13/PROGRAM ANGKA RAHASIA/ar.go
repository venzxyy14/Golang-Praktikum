package main

import "fmt"

func main() {
	var tebakan int
	percobaan := 0
	const kunci = 42

	for {
		percobaan++
		fmt.Print("Masukkan tebakan: ")
		fmt.Scan(&tebakan)

		if tebakan == kunci {
			break
		} else if tebakan < kunci {
			fmt.Println("Tebakan terlalu kecil!")
		} else if tebakan > kunci {
			fmt.Println("Tebakan terlalu besar!")
		}
	}

	fmt.Printf("Berhasil menebak dalam %d kali percobaan", percobaan)
}
