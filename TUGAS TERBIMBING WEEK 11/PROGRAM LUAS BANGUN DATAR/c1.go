package main

import (
	"fmt"
	"math"
)

func main() {
	var bangundatar, a, t, s, p, l, r float64

	fmt.Print("===== LUAS BANGUN DATAR =====\n1. Segitiga\n2. Persegi\n3. Persegi Panjang\n4. Lingkaran\n")
	fmt.Print("Masukkan pilihan anda: ")
	fmt.Scan(&bangundatar)

	switch bangundatar {
	case 1:
		fmt.Print("Masukkan alas: ")
		fmt.Scan(&a)
		fmt.Print("Masukkan tinggi: ")
		fmt.Scan(&t)
		lsegitiga := (a * t) / 2
		fmt.Print("Luas segitiga: ", lsegitiga)
	case 2:
		fmt.Print("Masukkan sisi: ")
		fmt.Scan(&s)
		lpersegi := s*s
		fmt.Print("Luas persegi: ", lpersegi)
	case 3: 
		fmt.Print("Masukkan panjang: ")
		fmt.Scan(&p)
		fmt.Print("Masukkan lebar: ")
		fmt.Scan(&l)
		lpersegipanjang := p*l
		fmt.Print("Luas persegi panjang: ", lpersegipanjang)
	case 4:
		fmt.Print("Masukkan jari-jari: ")
		fmt.Scan(&r)
		llingkaran := math.Pi * r * r
		fmt.Printf("Luas lingkaran: %.0f", llingkaran)
	default:
		fmt.Println("Pilihan tidak ada")
	}
}
