package main

import "fmt"

func tambah() {
	var a, b int
	println("Operasi Penjumlahan")
	println("Masukkan angka pertama: ")
	fmt.Scanln(&a)
	println("Masukkan angka kedua: ")
	fmt.Scanln(&b)
	fmt.Printf("Hasil penjumlahan %d + %d = %d\n", a, b, a+b)
}

func kurang() {
	var a, b int
	println("Operasi Pengurangan")
	println("Masukkan angka pertama: ")
	fmt.Scanln(&a)
	println("Masukkan angka kedua: ")
	fmt.Scanln(&b)
	fmt.Printf("Hasil pengurangan %d - %d = %d\n", a, b, a-b)

}

func kali() {
	var a, b int
	println("Operasi Perkalian")
	println("Masukkan angka pertama: ")
	fmt.Scanln(&a)
	println("Masukkan angka kedua: ")
	fmt.Scanln(&b)
	fmt.Printf("Hasil perkalian %d * %d = %d\n", a, b, a*b)
}

func bagi() {
	var a, b int
	println("Operasi Pembagian")
	println("Masukkan angka pertama: ")
	fmt.Scanln(&a)
	println("Masukkan angka kedua: ")
	fmt.Scanln(&b)
	fmt.Printf("Hasil pembagian %d / %d = %d\n", a, b, a/b)
}
