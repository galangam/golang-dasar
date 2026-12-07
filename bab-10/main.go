package main

import "fmt"

func main() {
	// 1. Array
	fmt.Println("=== Array ===")

	var angka [3]int

	angka[0] = 10
	angka[1] = 20
	angka[2] = 30

	fmt.Println("Array:", angka)
	fmt.Println("Elemen indeks 1:", angka[1])

	angkaBaru := [3]int{40, 50, 60}
	fmt.Println("Array langsung:", angkaBaru)

	// 2. Slice
	fmt.Println("\n=== Slice ===")

	nilai := []int{10, 20, 30}

	fmt.Println("Slice awal:", nilai)
	fmt.Println("Elemen indeks 0:", nilai[0])

	// Menambahkan elemen menggunakan append
	nilai = append(nilai, 40)

	fmt.Println("Slice setelah append:", nilai)

	// Membuat slice dari array
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]

	fmt.Println("Array sumber:", arr)
	fmt.Println("Slice dari array:", slice)

	// 3. Map
	fmt.Println("\n=== Map ===")

	nilaiSiswa := map[string]int{
		"Andi": 90,
		"Budi": 85,
	}

	fmt.Println("Nilai Andi:", nilaiSiswa["Andi"])

	// Menambahkan data ke map
	nilaiSiswa["Citra"] = 88

	fmt.Println("Nilai Citra:", nilaiSiswa["Citra"])

	// Mengecek keberadaan key
	nilai, ok := nilaiSiswa["Dina"]

	if ok {
		fmt.Println("Nilai Dina:", nilai)
	} else {
		fmt.Println("Dina tidak ditemukan")
	}

	// Menghapus data dari map
	delete(nilaiSiswa, "Budi")

	_, ditemukan := nilaiSiswa["Budi"]

	fmt.Println("Budi masih tersedia:", ditemukan)
}