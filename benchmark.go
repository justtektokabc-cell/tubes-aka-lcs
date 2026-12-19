package main

import (
	"time"
)

// Batas maksimum ukuran input untuk eksekusi rekursif naif
const BatasRekursif = 15

// Batas maksimum ukuran prefiks DNA yang didukung tabelDP
const BatasIteratif = 10000

// TitikUji menyimpan hasil pengukuran empiris untuk satu pasangan ukuran (n, m)
type TitikUji struct {
	UkuranN            int     `json:"ukuranN"`
	UkuranM            int     `json:"ukuranM"`
	AdaLCS             bool    `json:"adaLCS"`
	PanjangLCS         int     `json:"panjangLCS"`
	PersenMirip        float64 `json:"persenMirip"`
	JarakMutasi        int     `json:"jarakMutasi"`
	IteratifDijalankan bool    `json:"iteratifDijalankan"`
	WaktuIteratifUs    float64 `json:"waktuIteratifUs"`
	OperasiIteratif    int     `json:"operasiIteratif"`
	StatusIter         string  `json:"statusIter"`
	RekursifDijalankan bool    `json:"rekursifDijalankan"`
	WaktuRekursifUs    float64 `json:"waktuRekursifUs"`
	OperasiRekursif    int     `json:"operasiRekursif"`
	PanggilanRekursif  int     `json:"panggilanRekursif"`
	StatusRek          string  `json:"statusRek"`
	CekSama            string  `json:"cekSama"`
}

// HasilBenchmark menyimpan keseluruhan hasil pengujian per-n untuk dikirim ke browser
type HasilBenchmark struct {
	Berhasil    bool       `json:"berhasil"`
	PesanError  string     `json:"pesanError"`
	JudulUji    string     `json:"judulUji"`
	ModeAlgo    string     `json:"modeAlgo"`
	TitikAkhir  TitikUji   `json:"titikAkhir"`
	DaftarTitik []TitikUji `json:"daftarTitik"`
}

func namaLengkapPasangan(kode string) string {
	switch kode {
	case "hd":
		return "Manusia vs Anjing"
	case "hc":
		return "Manusia vs Simpanse"
	case "cd":
		return "Anjing vs Simpanse"
	default:
		return "Pasangan Tidak Dikenal"
	}
}

func hitungPersenMirip(panjangLCS, n, m int) float64 {
	var pembagi int
	if n < m {
		pembagi = n
	} else {
		pembagi = m
	}
	if pembagi <= 0 {
		return 0.0
	}
	return (float64(panjangLCS) / float64(pembagi)) * 100.0
}

func ukurSatuTitik(s1, s2 string, n, m int, modeAlgo string) TitikUji {
	var titik TitikUji
	var mulai time.Time
	var durasiNs int64
	var hasilIter, hasilRek, ulang, jumlahUlang int
	var jalankanIter, jalankanRek bool

	titik.UkuranN = n
	titik.UkuranM = m

	jalankanIter = (modeAlgo == "keduanya" || modeAlgo == "iteratif")
	jalankanRek = (modeAlgo == "keduanya" || modeAlgo == "rekursif")

	// 1. Pengukuran Algoritma Iteratif (Dynamic Programming)
	if jalankanIter {
		if n <= 100 && m <= 100 {
			jumlahUlang = 40
		} else {
			jumlahUlang = 1
		}

		mulai = time.Now()
		for ulang = 0; ulang < jumlahUlang; ulang++ {
			hasilIter = lcsIteratif(s1, s2, n, m)
		}
		durasiNs = time.Since(mulai).Nanoseconds()

		titik.IteratifDijalankan = true
		titik.OperasiIteratif = jumlahOperasi
		titik.WaktuIteratifUs = (float64(durasiNs) / float64(jumlahUlang)) / 1000.0
		titik.StatusIter = "selesai"
	} else {
		titik.IteratifDijalankan = false
		titik.StatusIter = "tidak dipilih"
	}

	// 2. Pengukuran Algoritma Rekursif Naif (Top-Down)
	if jalankanRek {
		if n <= BatasRekursif && m <= BatasRekursif {
			jumlahOperasi = 0
			jumlahPanggilan = 0

			mulai = time.Now()
			hasilRek = lcsRekursif(s1, s2, n, m)
			durasiNs = time.Since(mulai).Nanoseconds()

			titik.RekursifDijalankan = true
			titik.WaktuRekursifUs = float64(durasiNs) / 1000.0
			titik.OperasiRekursif = jumlahOperasi
			titik.PanggilanRekursif = jumlahPanggilan
			titik.StatusRek = "selesai"
		} else {
			titik.RekursifDijalankan = false
			titik.StatusRek = "dilewati"
		}
	} else {
		titik.RekursifDijalankan = false
		titik.StatusRek = "tidak dipilih"
	}

	// 3. Penentuan nilai LCS, kemiripan, jarak mutasi, dan konsistensi hasil
	if titik.IteratifDijalankan {
		titik.AdaLCS = true
		titik.PanjangLCS = hasilIter
	} else if titik.RekursifDijalankan {
		titik.AdaLCS = true
		titik.PanjangLCS = hasilRek
	} else {
		titik.AdaLCS = false
		titik.PanjangLCS = -1
	}

	if titik.AdaLCS {
		titik.PersenMirip = hitungPersenMirip(titik.PanjangLCS, n, m)
		titik.JarakMutasi = (n - titik.PanjangLCS) + (m - titik.PanjangLCS)
	}

	if titik.IteratifDijalankan && titik.RekursifDijalankan {
		if hasilIter == hasilRek {
			titik.CekSama = "Sama"
		} else {
			titik.CekSama = "BEDA"
		}
	} else {
		titik.CekSama = "-"
	}

	return titik
}

func jalankanBenchmarkPerN(modeInput, kodePasangan, s1Manual, s2Manual string, nInput, mInput int, pakaiDefaultN, pakaiDefaultM bool, modeAlgo string) HasilBenchmark {
	var hasil HasilBenchmark
	var s1, s2 string
	var n, m, batasS1, batasS2, i, k, mk, prevK int
	var satuTitik TitikUji

	hasil.ModeAlgo = modeAlgo

	if modeInput == "manual" {
		s1 = bersihkan(s1Manual)
		s2 = bersihkan(s2Manual)
		hasil.JudulUji = "Input Manual"
		if len(s1) == 0 || len(s2) == 0 {
			hasil.Berhasil = false
			hasil.PesanError = "Kedua teks DNA manual harus berisi minimal 1 huruf basa valid (A, C, G, atau T)."
			return hasil
		}
	} else {
		ambilPasangan(kodePasangan, &s1, &s2)
		hasil.JudulUji = namaLengkapPasangan(kodePasangan)
		if len(s1) == 0 || len(s2) == 0 {
			hasil.Berhasil = false
			hasil.PesanError = "Dataset DNA kosong atau gagal dimuat. Pastikan file di folder data/ tersedia."
			return hasil
		}
	}

	batasS1 = len(s1)
	if batasS1 > BatasIteratif {
		batasS1 = BatasIteratif
	}
	batasS2 = len(s2)
	if batasS2 > BatasIteratif {
		batasS2 = BatasIteratif
	}

	if pakaiDefaultN {
		n = batasS1
	} else {
		n = nInput
	}

	if pakaiDefaultM {
		m = batasS2
	} else {
		m = mInput
	}

	if n < 1 || n > batasS1 {
		hasil.Berhasil = false
		hasil.PesanError = "Nilai n harus berada di antara 1 sampai panjang DNA pertama tersedia (maksimal 10.000)."
		return hasil
	}
	if m < 1 || m > batasS2 {
		hasil.Berhasil = false
		hasil.PesanError = "Nilai m harus berada di antara 1 sampai panjang DNA kedua tersedia (maksimal 10.000)."
		return hasil
	}

	if modeAlgo != "keduanya" && modeAlgo != "iteratif" && modeAlgo != "rekursif" {
		modeAlgo = "keduanya"
		hasil.ModeAlgo = modeAlgo
	}

	if n <= 25 {
		for k = 1; k <= n; k++ {
			if k == n {
				mk = m
			} else {
				mk = (m*k + n/2) / n
				if mk < 1 {
					mk = 1
				}
			}
			satuTitik = ukurSatuTitik(s1, s2, k, mk, modeAlgo)
			hasil.DaftarTitik = append(hasil.DaftarTitik, satuTitik)
		}
	} else {
		prevK = 0
		for i = 1; i <= 12; i++ {
			if i == 12 {
				k = n
			} else {
				k = (n*i + 6) / 12
				if k < 1 {
					k = 1
				}
			}
			if k > prevK {
				if k == n {
					mk = m
				} else {
					mk = (m*k + n/2) / n
					if mk < 1 {
						mk = 1
					}
				}
				satuTitik = ukurSatuTitik(s1, s2, k, mk, modeAlgo)
				hasil.DaftarTitik = append(hasil.DaftarTitik, satuTitik)
				prevK = k
			}
		}
	}

	if len(hasil.DaftarTitik) > 0 {
		hasil.TitikAkhir = hasil.DaftarTitik[len(hasil.DaftarTitik)-1]
	}

	hasil.Berhasil = true
	hasil.PesanError = ""
	return hasil
}