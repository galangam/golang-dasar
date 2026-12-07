package main

import "fmt"

// 1. Deklarasi Interface
type BisaBerjalan interface {
	Jalan()
}

// 2. Deklarasi Struct
type Manusia struct {
	Nama string
}

type Robot struct {
	Kode string
}

// 3. Implementasi Method pada Manusia
func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

// 4. Implementasi Method pada Robot
func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// 5. Function dengan Parameter Interface
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// 6. Function dengan Empty Interface
func CetakData(data interface{}) {
	fmt.Println("Data:", data)
}

// 7. Function dengan Type Switch
func PeriksaTipe(data interface{}) {
	switch nilai := data.(type) {
	case string:
		fmt.Println("Tipe data: string")
		fmt.Println("Panjang karakter:", len(nilai))

	case int:
		fmt.Println("Tipe data: int")
		fmt.Println("Nilai dikali 2:", nilai*2)

	case bool:
		fmt.Println("Tipe data: bool")
		fmt.Println("Nilai:", nilai)

	default:
		fmt.Printf("Tipe data tidak dikenali: %T\n", nilai)
	}
}

func main() {
	// 1. Menggunakan Interface
	fmt.Println("=== Menggunakan Interface ===")

	m := Manusia{
		Nama: "Andi",
	}

	r := Robot{
		Kode: "RX-01",
	}

	Gerakkan(m)
	Gerakkan(r)

	// 2. Menggunakan Empty Interface
	fmt.Println("\n=== Empty Interface ===")

	CetakData("Belajar Golang")
	CetakData(100)

	// 3. Menggunakan Type Switch
	fmt.Println("\n=== Type Switch ===")

	PeriksaTipe("Belajar Golang")
	PeriksaTipe(100)
	PeriksaTipe(true)
}