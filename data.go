package main

import (
	"fmt"
	"os"
)

// Variabel global penyimpan sekuens DNA utuh dari masing-masing file dataset
var dnaHuman string
var dnaChimpanzee string
var dnaDog string

// bersihkan menyaring string s secara manual agar hanya menyisakan huruf
// basa DNA valid (A, C, G, T) dalam huruf kapital.
func bersihkan(s string) string {
	var i int
	var c byte
	var hasil []byte

	for i = 0; i < len(s); i++ {
		c = s[i]
		if c >= 'a' && c <= 'z' {
			c = c - ('a' - 'A')
		}
		if c == 'A' || c == 'C' || c == 'G' || c == 'T' {
			hasil = append(hasil, c)
		}
	}

	return string(hasil)
}

// bacaSatuFile membuka file teks DNA, membaca satu baris token sekuens,
// menutup file, lalu membersihkan karakternya.
func bacaSatuFile(namaFile string) string {
	var file *os.File
	var err error
	var mentah, bersih string

	file, err = os.Open(namaFile)
	if err != nil {
		fmt.Println("PERINGATAN: Gagal membuka file", namaFile, "->", err)
		return ""
	}

	fmt.Fscan(file, &mentah)
	file.Close()

	bersih = bersihkan(mentah)
	return bersih
}

// muatDNA memuat ketiga dataset DNA dari folder data/ ke memori global.
func muatDNA() {
	dnaHuman = bacaSatuFile("data/data_human.txt")
	dnaChimpanzee = bacaSatuFile("data/data_chimpanzee.txt")
	dnaDog = bacaSatuFile("data/data_dog.txt")

	fmt.Println("=== DATA DNA DIMUAT ===")
	fmt.Println("Panjang DNA Manusia   :", len(dnaHuman), "basa")
	fmt.Println("Panjang DNA Simpanse  :", len(dnaChimpanzee), "basa")
	fmt.Println("Panjang DNA Anjing    :", len(dnaDog), "basa")
	fmt.Println("=======================")
}

// ambilPasangan mengisi pointer s1 dan s2 sesuai kode pasangan spesies:
// "hd" = Manusia vs Anjing, "hc" = Manusia vs Simpanse, "cd" = Anjing vs Simpanse.
func ambilPasangan(kode string, s1, s2 *string) {
	switch kode {
	case "hd":
		*s1 = dnaHuman
		*s2 = dnaDog
	case "hc":
		*s1 = dnaHuman
		*s2 = dnaChimpanzee
	case "cd":
		*s1 = dnaDog
		*s2 = dnaChimpanzee
	default:
		*s1 = ""
		*s2 = ""
	}
}