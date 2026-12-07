package main

import "fmt"

func main() {
	// 1. Operator Aritmatika
	fmt.Println(" OPERATOR ARITMATIKA ")

	a := 10
	b := 3

	fmt.Println("Penjumlahan:", a+b)
	fmt.Println("Pengurangan:", a-b)
	fmt.Println("Perkalian:", a*b)
	fmt.Println("Pembagian:", a/b)
	fmt.Println("Modulus:", a%b)

	// 2. Operator Perbandingan
	fmt.Println("\n OPERATOR PERBANDINGAN ")

	x := 5
	y := 7

	fmt.Println("Sama dengan:", x == y)
	fmt.Println("Tidak sama dengan:", x != y)
	fmt.Println("Lebih besar:", x > y)
	fmt.Println("Lebih kecil:", x < y)
	fmt.Println("Lebih besar atau sama:", x >= y)
	fmt.Println("Lebih kecil atau sama:", x <= y)

	// 3. Operator Logika
	fmt.Println("\n OPERATOR LOGIKA ")

	benar := true
	salah := false

	fmt.Println("AND:", benar && salah)
	fmt.Println("OR:", benar || salah)
	fmt.Println("NOT:", !benar)
}