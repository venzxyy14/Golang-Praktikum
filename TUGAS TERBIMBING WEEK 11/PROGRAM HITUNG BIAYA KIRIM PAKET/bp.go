package main
import "fmt"

func main(){
	var b,m int
	var z string

	fmt.Print("Masukkan kode zona: ")
	fmt.Scan(&z)
	fmt.Print("Masukkan berat paket: ")
	fmt.Scan(&m)

	switch {
	case m <= 0:
		fmt.Print("Error: berat paket tidak valid")
	case (z == "JKT" || z == "BDG" || z == "SBY") && m <= 2:
		b = 10000
		fmt.Printf("Total Biaya Kirim: Rp%d", b)
	case (z == "JKT" || z == "BDG" || z == "SBY") && m > 2:
		b = 10000 + ((m - 2)*3000)
		fmt.Printf("Total Biaya Kirim: Rp%d", b)
	case (z == "DPS" || z == "MKS" || z == "MDN") && m <= 2:
		b = 20000
		fmt.Printf("Total Biaya Kirim: Rp%d", b)
	case (z == "DPS" || z == "MKS" || z == "MDN") && m > 2:
		b = 20000 + ((m - 2)*5000)
		fmt.Printf("Total Biaya Kirim: Rp%d", b)
		default:
		fmt.Print("Error: kode zona tidak valid")
	}
}