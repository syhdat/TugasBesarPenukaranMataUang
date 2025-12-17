package main

import (
	"fmt"
)

// Fungsi mengulang karakter
func repeatChar(char string, n int) {
	for i := 0; i < n; i++ {
		fmt.Print(char)
	}
}

// Fungsi membagi teks menjadi kata (tanpa strings.Split)
func splitWords(text string) []string {
	words := []string{}
	word := ""

	for i := 0; i < len(text); i++ {
		ch := text[i]

		if ch == ' ' {
			if word != "" {
				words = append(words, word)
				word = ""
			}
		} else {
			word += string(ch)
		}
	}

	if word != "" {
		words = append(words, word)
	}
	return words
}

// Fungsi untuk mencetak FYI wrap dan sejajar
func printWrapped(label, text string, labelWidth int, lineWidth int) {
	labelStr := fmt.Sprintf("%-*s: ", labelWidth, label)

	indent := ""
	for i := 0; i < len(labelStr); i++ {
		indent += " "
	}

	words := splitWords(text)
	line := ""
	firstLine := true

	for i := 0; i < len(words); i++ {
		w := words[i]

		// Jika panjang melebihi batas
		if len(line)+len(w)+1 > lineWidth {
			if firstLine {
				fmt.Println(labelStr + line)
				firstLine = false
			} else {
				fmt.Println(indent + line)
			}
			line = w
		} else {
			if line == "" {
				line = w
			} else {
				line += " " + w
			}
		}
	}

	// Cetak baris terakhir
	if firstLine {
		fmt.Println(labelStr + line)
	} else {
		fmt.Println(indent + line)
	}
}

// ======================================================================
//
//	PROGRAM UTAMA
//
// ======================================================================
func main() {
	var pilihan int
	var jumlah float64
	var lanjut string
	var valid bool
	var totalTransaksi int
	var totalRupiah float64

	kursDolar := 15750.0
	kursEuro := 17250.0
	kursPoundsterling := 20100.0

	fmt.Print("=")
	repeatChar("=", 50)
	fmt.Println()
	fmt.Println("  PROGRAM PENUKARAN MATA UANG KE RUPIAH")
	fmt.Print("=")
	repeatChar("=", 50)
	fmt.Println()

	// Loop utama
	for {
		fmt.Println("\nDaftar Mata Uang:")
		fmt.Println("1. USD - Dolar Amerika")
		fmt.Println("2. EUR - Euro")
		fmt.Println("3. GBP - Poundsterling Inggris")
		fmt.Println("0. Keluar")
		repeatChar("-", 52)
		fmt.Println()

		fmt.Print("Pilih mata uang (0-3): ")
		fmt.Scan(&pilihan)

		if pilihan == 0 {
			break
		}

		valid = pilihan >= 1 && pilihan <= 3
		if !valid {
			fmt.Println("\n❌ Pilihan tidak valid!")
			continue
		}

		fmt.Print("Masukkan jumlah uang: ")
		fmt.Scan(&jumlah)

		if jumlah <= 0 {
			fmt.Println("\n❌ Jumlah harus lebih dari 0!")
			continue
		}

		var hasil float64
		var namaMataUang, pengetahuan string

		switch pilihan {
		case 1:
			namaMataUang = "USD (Dolar Amerika)"
			pengetahuan = "Dolar AS adalah mata uang resmi Amerika Serikat, diperkenalkan pada 1792 dan dibagi menjadi 100 sen. Uang kertasnya berupa Federal Reserve Notes yang dikenal sebagai greenback karena warna hijau khasnya."
			hasil = jumlah * kursDolar

		case 2:
			namaMataUang = "EUR (Euro)"
			pengetahuan = "Euro adalah mata uang Uni Eropa, juga paling banyak diperdagangkan kedua di dunia setelah dolar A.S. Pada 2019, lebih dari 1,3 triliun Euro beredar, menjadikannya salah satu mata uang dengan nilai tertinggi di dunia."
			hasil = jumlah * kursEuro

		case 3:
			namaMataUang = "GBP (Poundsterling)"
			pengetahuan = "Pound sterling adalah mata uang Britania Raya, bertahan lebih dari 600 tahun. Nama pound sterling merujuk pada satu pound perak yang dulu menjadi dasar nilainya."
			hasil = jumlah * kursPoundsterling
		}

		// OUTPUT
		fmt.Println()
		repeatChar("=", 52)
		fmt.Println()
		fmt.Printf("Mata Uang  : %s\n", namaMataUang)
		fmt.Printf("Jumlah     : %.2f\n", jumlah)
		fmt.Printf("Hasil      : Rp %.2f\n", hasil)
		printWrapped("FYI", pengetahuan, 11, 50)

		repeatChar("=", 52)
		fmt.Println()

		// Statistik
		totalTransaksi++
		totalRupiah += hasil

		fmt.Print("\nLanjut konversi lagi? (yes/no): ")
		fmt.Scan(&lanjut)

		if lanjut == "no" {
			break
		}
	}

	fmt.Println("\n✅ Terima kasih telah menggunakan program ini!")
}
