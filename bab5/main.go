package main

import "fmt"

func main() {
	// Deklarasi konstanta
	const phi = 3.14
	const aplikasi = "Belajar Golang"

	// Konstanta tanpa tipe
	const angka = 10 // Tipe akan disesuaikan saat digunakan

	// Konstanta dengan tipe tertentu
	const umur int = 25

	// Grup konstanta
	const (
		satu = 1
		dua  = 2
		tiga = 3
	)

	// iota untuk nilai berurutan
	const (
		A = iota // 0
		B        // 1
		C        // 2
	)

	fmt.Println(phi, aplikasi)
	fmt.Println(angka, umur)
	fmt.Println(satu, dua, tiga)
	fmt.Println(A, B, C)
}