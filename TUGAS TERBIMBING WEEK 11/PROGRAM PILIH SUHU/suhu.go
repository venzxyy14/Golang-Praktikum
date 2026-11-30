package main

import (
	"fmt"
)

func main() {
	var c, f, r, k float64
	var suhu string
	fmt.Print("Masukkan suhu dalam celcius: ")
	fmt.Scan(&c)
	fmt.Print("===== KONVERSI SUHU =====\n1. Fahrenheit\n2. Kelvin\n3. Reamur\n")
	fmt.Print("Masukkan pilihan anda: ")
	fmt.Scan(&suhu)

	switch suhu {
	case "Fahreinheit", "fahreinheit", "1":
		f = ((9 * c)/5) + 32
		fmt.Printf("Fahreinheit: %.2fF°", f)
	case "Kelvin", "kelvin", "2":
		k = c + 273.15
		fmt.Printf("Kelvin: %.2f°K", k)
	case "Reamur", "reamur", "3": 
		r = (c*4)/5
		fmt.Printf("Reamur: %.2f°R", r)
	default:
		fmt.Println("Pilihan tidak ada")
	}
}
