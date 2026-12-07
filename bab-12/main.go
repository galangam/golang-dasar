package main

import "fmt"

// Deklarasi Struct
type Mahasiswa struct {
	Nama string
	Umur int
}

// 1. Method sederhana
func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d tahun\n", m.Nama, m.Umur)
}

// 2. Method dengan Return Value
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// 3. Method dengan Value Receiver
func (m Mahasiswa) UbahNamaValue(nama string) {
	m.Nama = nama
}

// 4. Method dengan Pointer Receiver
func (m *Mahasiswa) UbahNamaPointer(nama string) {
	m.Nama = nama
}

func main() {
	// Membuat Variabel Struct
	mhs := Mahasiswa{
		Nama: "Rudi",
		Umur: 22,
	}

	// 1. Method Sederhana
	fmt.Println("=== Method Sederhana ===")

	mhs.Perkenalan()

	// 2. Method dengan Return Value
	fmt.Println("\n=== Method dengan Return Value ===")

	tahunLahir := mhs.TahunLahir(2026)

	fmt.Println("Tahun lahir:", tahunLahir)

	// 3. Value Receiver
	fmt.Println("\n=== Value Receiver ===")

	fmt.Println("Nama sebelum diubah:", mhs.Nama)

	mhs.UbahNamaValue("Budi")

	fmt.Println("Nama setelah diubah:", mhs.Nama)

	// 4. Pointer Receiver
	fmt.Println("\n=== Pointer Receiver ===")

	fmt.Println("Nama sebelum diubah:", mhs.Nama)

	mhs.UbahNamaPointer("Santi")

	fmt.Println("Nama setelah diubah:", mhs.Nama)
}