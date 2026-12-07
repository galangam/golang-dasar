package main

import "fmt"

func main() {
    // 1. Percabangan if, else if, else
    fmt.Println(" PERCABANGAN ")

    nilai := 85

    if nilai >= 90 {
        fmt.Println("Nilai A")
    } else if nilai >= 80 {
        fmt.Println("Nilai B")
    } else {
        fmt.Println("Nilai C atau di bawahnya")
    }

    // 2. Struktur pemilihan switch
    fmt.Println("\nSWITCH ")

    hari := "Senin"

    switch hari {
    case "Senin":
        fmt.Println("Awal minggu")
    case "Jumat":
        fmt.Println("Akhir minggu kerja")
    case "Sabtu", "Minggu":
        fmt.Println("Weekend!")
    default:
        fmt.Println("Hari biasa")
    }

    // 3. Perulangan for standar
    fmt.Println("\n FOR STANDAR ")

    for i := 0; i < 5; i++ {
        fmt.Println("Angka:", i)
    }

    // 4. Perulangan tanpa kondisi
    fmt.Println("\n FOR TANPA KONDISI ")

    for {
        fmt.Println("Perulangan dihentikan dengan break")
        break
    }

    // 5. Perulangan menggunakan range
    fmt.Println("\n FOR RANGE ")

    angka := []int{1, 2, 3, 4}

    for index, value := range angka {
        fmt.Println("Index:", index, "Nilai:", value)
    }

    // 6. Range tanpa menggunakan index
    fmt.Println("\n RANGE TANPA INDEX ")

    for _, value := range angka {
        fmt.Println("Nilai:", value)
    }
}