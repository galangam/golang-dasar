package main

import "fmt"

func main() {
	// Angka
	var usia int = 25
	var tinggi float32 = 175.5

	// String
	var nama string = "Golang"
	pesan := `Halo,
Ini adalah teks
dengan banyak baris.`

	// Boolean
	var aktif bool = true

	// Deklarasi tanpa tipe (short declaration)
	judul := "Belajar Golang"
	umur := 20
	lulus := true

	// Zero value
	var angka int

	// Konversi tipe
	var x int = 10
	var y float64 = float64(x)

	fmt.Println(usia, tinggi)
	fmt.Println(nama)
	fmt.Println(pesan)
	fmt.Println(aktif)
	fmt.Println(judul, umur, lulus)
	fmt.Println(angka)
	fmt.Println(x, y)
}