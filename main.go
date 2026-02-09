package main

const nama_Bapak = "Jokwoi"

func main() {

	// var nama string = "Evan"
	// var pesan string = `aku orang bukan orang jawa
	// aku suka makan bakso jawa`
	// var umur int = 21
	// var lulus bool

	// println("Hello, World!")
	// println("Nama saya ", nama)

	// println("Umur saya ", umur)
	// println(pesan)
	// println("Lulus:", lulus)

	// 	nama := "Evan"
	// 	umur := 21
	// 	lulus := false
	// 	pesan := `aku bukan orang jawa
	// aku suka makan bakso jawa`

	nama, alamat, umur, lulus, pesan := "Evan", "Jl. Merdeka No.1", 21, false, `aku bukan orang jawa
aku suka makan bakso jawa`

	println("Nama saya ", nama)
	println(alamat)
	println("Nama Bapak saya", nama_Bapak)
	println("Umur saya ", umur)
	println("Lulus:", lulus)
	println(pesan)

	print("\n")
	println("Ini pake fungsi dari file lain:")
	Conditional()
	print("\n")
	operator()
	print("\n")
	looping()

}
