package main

import "fmt"

var versi = "1.0.0"

func main() {
	// Keyword var
	var nama string = "Golang"
	var umur int = 25
	var status bool

	// Type inference
	var kota = "Jakarta"

	// Short declaration
	judul := "Belajar Golang"
	nilai := 90

	// Multiple declaration
	var a, b, c int = 1, 2, 3
	x, y, z := "A", "B", "C"

	// Mengganti nilai
	var jumlah int = 10
	jumlah = 15

	fmt.Println(nama, umur, status)
	fmt.Println(kota)
	fmt.Println(judul, nilai)
	fmt.Println(a, b, c)
	fmt.Println(x, y, z)
	fmt.Println(jumlah)
	fmt.Println("Versi:", versi)
}