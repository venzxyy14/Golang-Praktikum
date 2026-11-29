package main

import "fmt"

func main() {
    var a, b, c int 
	fmt.Print("Masukkan sisi pertama: ")
    fmt.Scan(&a)
	fmt.Print("Masukkan sisi kedua: ")
    fmt.Scan(&b)
	fmt.Print("Masukkan sisi ketiga: ")
    fmt.Scan(&c)


    if a > 0 && b > 0 && c > 0 && (a+b > c) && (a+c > b) && (b+c > a) {
        if a == b && b == c {
            fmt.Println("Segitiga sama sisi")
        } else if (a*a+b*b == c*c) || (a*a+c*c == b*b) || (b*b+c*c == a*a) {
            fmt.Println("Segitiga siku-siku")
        } else if a == b || a == c || b == c {
            fmt.Println("Segitiga sama kaki")
        } else {
            fmt.Println("Segitiga sembarang")
        }
    } else {
        fmt.Println("Segitiga tidak dapat dibangun")
    }
}