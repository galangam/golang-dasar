package main

import "fmt"

// Function tanpa parameter
func sapa() {
	fmt.Println("Halo, selamat belajar Golang!")
}


// Function dengan parameter
func halo(nama string) {
	fmt.Println("Halo", nama)
}

// Function dengan beberapa parameter
func tambah(a, b int) {
	fmt.Println("Hasil penjumlahan:", a+b)
}

// Function dengan return value
func kali(a, b int) int {
	return a * b
}

// Function dengan multiple return value
func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// Function dengan named return
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	// 1. Function tanpa parameter
	fmt.Println("=== FUNCTION TANPA PARAMETER ===")
	sapa()

	// 2. Function dengan parameter
	fmt.Println("\n=== FUNCTION DENGAN PARAMETER ===")
	halo("Galang")
	tambah(10, 5)

	// 3. Function dengan return value
	fmt.Println("\n=== FUNCTION RETURN VALUE ===")
	hasil := kali(5, 4)
	fmt.Println("Hasil perkalian:", hasil)

	// 4. Multiple return value
	fmt.Println("\n=== MULTIPLE RETURN VALUE ===")
	jumlah, perkalian := hitung(10, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	// 5. Named return
	fmt.Println("\n=== NAMED RETURN ===")
	fmt.Println("Hasil pembagian:", bagi(20, 4))

	// 6. Function as value
	fmt.Println("\n=== FUNCTION AS VALUE ===")
	sapaVariabel := func(nama string) {
		fmt.Println("Halo", nama)
	}

	sapaVariabel("Golang")
}