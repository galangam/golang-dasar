package main

import "fmt"

// Fungsi tanpa pointer
func ubahTanpaPointer(x int) {
	x = 100
}

// Fungsi dengan pointer
func ubahDenganPointer(x *int) {
	*x = 100
}

func main() {
	// 1. Deklarasi dan Penggunaan Pointer
	fmt.Println("=== Deklarasi dan Penggunaan Pointer ===")

	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)
	fmt.Println("Nilai melalui pointer:", *ptr)

	// 2. Pointer dan Function
	fmt.Println("\n=== Pointer dan Function ===")

	nilai := 10

	ubahTanpaPointer(nilai)
	fmt.Println("Nilai tanpa pointer:", nilai)

	ubahDenganPointer(&nilai)
	fmt.Println("Nilai dengan pointer:", nilai)

	// 3. Pointer Default (new)
	fmt.Println("\n=== Pointer Default (new) ===")

	angkaBaru := new(int)
	*angkaBaru = 50

	fmt.Println("Nilai dari pointer new:", *angkaBaru)
}