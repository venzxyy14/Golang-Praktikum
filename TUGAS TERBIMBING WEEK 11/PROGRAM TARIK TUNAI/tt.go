package main

import "fmt"

func main(){

	var st, tt, sa, menu, jml float64

	fmt.Print("Masukkan saldo awal: ")
	fmt.Scan(&sa)
	jml = sa

	for i := 2; i >= 2; i++ {
		fmt.Print("===== MENU =====\n1. Setor Tunai\n2. Cek Saldo\n3. Tarik Tunai\n0. Keluar\n")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&menu)

		switch menu {
		case 1 :
			fmt.Print("Masukkan jumlah setor tunai: ")
			fmt.Scan(&st)
			jml = jml + st
			fmt.Println("Jumlah Saldo: Rp", jml)

		case 2 :
			fmt.Println("Jumlah Saldo: Rp", jml)
		case 3 :
			fmt.Print("Masukkan jumlah saldo yang ingin ditarik: ")
			fmt.Scan(&tt)
			if tt <= jml {
				jml = jml - tt
				fmt.Println("Penarikan berhasil, Jumlah Saldo: Rp", jml)
			} else if tt > jml {
				fmt.Println("Maaf saldo kamu tidak cukup.")
			}
		case 0 :
			i = 0 
			fmt.Println("Terima Kasih!")

		default: 
			fmt.Print("Pilihan tidak ada")
		}
	}
}