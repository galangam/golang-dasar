package main

import "fmt"

// Deklarasi Struct Alamat
type Alamat struct {
	Kota  string
	Jalan string
}

// Deklarasi Struct Mahasiswa
type Mahasiswa struct {
	Nama   string
	Umur   int
	Aktif  bool
	Alamat Alamat
}

// Fungsi untuk mengubah umur menggunakan pointer
func ubahUmur(m *Mahasiswa) {
	m.Umur = 25
}

func main() {
	// 1. Membuat Variabel dari Struct
	fmt.Println("=== Membuat Variabel dari Struct ===")

	var mhs1 Mahasiswa

	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true

	fmt.Println("Nama:", mhs1.Nama)
	fmt.Println("Umur:", mhs1.Umur)
	fmt.Println("Aktif:", mhs1.Aktif)

	// 2. Struct Literal
	fmt.Println("\n=== Struct Literal ===")

	mhs2 := Mahasiswa{
		Nama:  "Ani",
		Umur:  22,
		Aktif: false,
	}

	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)
	fmt.Println("Aktif:", mhs2.Aktif)

	// 3. Struct di Dalam Struct
	fmt.Println("\n=== Struct di Dalam Struct ===")

	mhs3 := Mahasiswa{
		Nama: "Citra",
		Umur: 21,
		Alamat: Alamat{
			Kota:  "Bandung",
			Jalan: "Jl. Merdeka",
		},
	}

	fmt.Println("Nama:", mhs3.Nama)
	fmt.Println("Umur:", mhs3.Umur)
	fmt.Println("Kota:", mhs3.Alamat.Kota)
	fmt.Println("Jalan:", mhs3.Alamat.Jalan)

	// 4. Pointer ke Struct
	fmt.Println("\n=== Pointer ke Struct ===")

	mhs4 := Mahasiswa{
		Nama: "Doni",
		Umur: 20,
	}

	fmt.Println("Umur sebelum diubah:", mhs4.Umur)

	ubahUmur(&mhs4)

	fmt.Println("Umur setelah diubah:", mhs4.Umur)
}