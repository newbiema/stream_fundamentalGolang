package main

import (
	"fmt"
)

func main() {
	for {
		println("\n")
		println("Kalkulator v.1")
		println("Pilih operasi yang ingin dilakukan:")
		println("1. Penjumlahan")
		println("2. Pengurangan")
		println("3. Perkalian")
		println("4. Pembagian")

		var pilihan int
		println("Masukkan pilihan Anda: ")
		fmt.Scanln(&pilihan)
		if pilihan == 1 {
			tambah()
		} else if pilihan == 2 {
			kurang()
		} else if pilihan == 3 {
			kali()
		} else if pilihan == 4 {
			bagi()
		} else {
			println("Pilihan tidak valid")
		}
	}

}
