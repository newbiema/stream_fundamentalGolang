package main

func Conditional() {
	total_belanja := 10000
	if total_belanja >= 20000 {
		println("Selamat Anda mendapatkan diskon 10%")
	} else if total_belanja >= 10000 {
		println("Selamat Anda mendapatkan diskon 5%")
	} else {
		println("Maaf Anda tidak mendapatkan diskon")
	}

	switch total_belanja {
	case 10000:
		println("Total belanja Anda adalah 10.000")
	case 20000:
		println("Total belanja Anda adalah 20.000")
	default:
		println("Total belanja Anda tidak terdaftar")
	}

}
