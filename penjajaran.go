package main

// Batas maksimum karakter K untuk penampil penjajaran horizontal
const BatasPenjajaran = 300

// HasilPenjajaran menyimpan data penjajaran Sejajar Posisi dan Anggota LCS
type HasilPenjajaran struct {
	Berhasil      bool    `json:"berhasil"`
	PesanError    string  `json:"pesanError"`
	LabelS1       string  `json:"labelS1"`
	LabelS2       string  `json:"labelS2"`
	PanjangK      int     `json:"panjangK"`
	AtasPosisi    string  `json:"atasPosisi"`
	TengahPosisi  string  `json:"tengahPosisi"`
	BawahPosisi   string  `json:"bawahPosisi"`
	CocokPosisi   int     `json:"cocokPosisi"`
	PersenPosisi  float64 `json:"persenPosisi"`
	AtasLCS       string  `json:"atasLCS"`
	TengahLCS     string  `json:"tengahLCS"`
	BawahLCS      string  `json:"bawahLCS"`
	PanjangLCS    int     `json:"panjangLCS"`
	TotalKolomLCS int     `json:"totalKolomLCS"`
	PersenLCS     float64 `json:"persenLCS"`
}

func labelIndividuPasangan(kode string, label1, label2 *string) {
	switch kode {
	case "hd":
		*label1 = "Manusia"
		*label2 = "Anjing"
	case "hc":
		*label1 = "Manusia"
		*label2 = "Simpanse"
	case "cd":
		*label1 = "Anjing"
		*label2 = "Simpanse"
	default:
		*label1 = "DNA 1"
		*label2 = "DNA 2"
	}
}

func prosesPenjajaran(modeInput, kodePasangan, s1Manual, s2Manual string, kInput int) HasilPenjajaran {
	var hasil HasilPenjajaran
	var s1, s2 string
	var k1, k2, kMin, i, cocokPosisi int
	var bufAtas, bufTengah, bufBawah []byte
	var atasLCS, tengahLCS, bawahLCS string
	var panjangLCS int

	if modeInput == "manual" {
		s1 = bersihkan(s1Manual)
		s2 = bersihkan(s2Manual)
		hasil.LabelS1 = "DNA 1"
		hasil.LabelS2 = "DNA 2"
	} else {
		ambilPasangan(kodePasangan, &s1, &s2)
		labelIndividuPasangan(kodePasangan, &hasil.LabelS1, &hasil.LabelS2)
	}

	if len(s1) == 0 || len(s2) == 0 {
		hasil.Berhasil = false
		hasil.PesanError = "Sekuens DNA kosong. Pastikan dataset tersedia atau isi DNA manual terlebih dahulu."
		return hasil
	}

	if kInput < 1 || kInput > BatasPenjajaran {
		hasil.Berhasil = false
		hasil.PesanError = "Nilai K harus berada di antara 1 sampai 300 karakter."
		return hasil
	}

	k1 = kInput
	if k1 > len(s1) {
		k1 = len(s1)
	}
	k2 = kInput
	if k2 > len(s2) {
		k2 = len(s2)
	}

	kMin = k1
	if k2 < kMin {
		kMin = k2
	}

	cocokPosisi = 0
	for i = 0; i < kMin; i++ {
		bufAtas = append(bufAtas, s1[i])
		bufBawah = append(bufBawah, s2[i])
		if s1[i] == s2[i] {
			bufTengah = append(bufTengah, '|')
			cocokPosisi++
		} else {
			bufTengah = append(bufTengah, ' ')
		}
	}

	hasil.PanjangK = kMin
	hasil.AtasPosisi = string(bufAtas)
	hasil.TengahPosisi = string(bufTengah)
	hasil.BawahPosisi = string(bufBawah)
	hasil.CocokPosisi = cocokPosisi
	if kMin > 0 {
		hasil.PersenPosisi = (float64(cocokPosisi) / float64(kMin)) * 100.0
	}

	penjajaranLCS(s1, s2, k1, k2, &atasLCS, &tengahLCS, &bawahLCS, &panjangLCS)
	hasil.AtasLCS = atasLCS
	hasil.TengahLCS = tengahLCS
	hasil.BawahLCS = bawahLCS
	hasil.PanjangLCS = panjangLCS
	hasil.TotalKolomLCS = len(tengahLCS)
	hasil.PersenLCS = hitungPersenMirip(panjangLCS, k1, k2)

	hasil.Berhasil = true
	hasil.PesanError = ""
	return hasil
}