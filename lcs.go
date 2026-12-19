package main

const NMAX = 10005
type tabel [NMAX][NMAX]int32

var tabelDP tabel
var jumlahOperasi int
var jumlahPanggilan int




func lcsIteratif(s1, s2 string, n, m int) int {
	var i, j int
	jumlahOperasi = 0
	
	for i = 0; i <= n; i++ {
		tabelDP[i][0] = 0
	}
	for j = 0; j <= m; j++ {
		tabelDP[0][j] = 0
	}

	for i = 1; i <= n; i++ {
		for j = 1; j <= m; j++ {
			jumlahOperasi++
			if s1[i-1] == s2[j-1] {
				tabelDP[i][j] = tabelDP[i-1][j-1] + 1
			}else if tabelDP[i-1][j] > tabelDP[i][j-1] {
				tabelDP[i][j] = tabelDP[i-1][j]
			}else {
				tabelDP[i][j] = tabelDP[i][j-1]
			}
		}
	}

	return int(tabelDP[n][m])
}

func lcsRekursif(s1, s2 string, n, m int) int {
	var atas, kiri, hasil int

	jumlahPanggilan++

	if n == 0 || m == 0 {
		hasil = 0
	}else {
		jumlahOperasi++
		if s1[n-1] == s2[m-1] {
			hasil = 1 + lcsRekursif(s1, s2, n-1, m-1)
		}else {
			atas = lcsRekursif(s1, s2, n-1, m)
			kiri = lcsRekursif(s1, s2, n, m-1)
			if atas > kiri {
				hasil = atas
			}else {
				hasil = kiri
			}
		}
	}

	return hasil
}

func penjajaranLCS(s1, s2 string, n, m int, atas, tengah, bawah *string, panjangLCS *int) {
	var bufAtas, bufTengah, bufBawah [610]byte
	var i, j, idx, k int

	*panjangLCS = lcsIteratif(s1, s2, n, m)

	i = n
	j = m
	idx = 0
	for i > 0 && j > 0 {
		if s1[i-1] == s2[j-1] {
			bufAtas[idx] = s1[i-1]
			bufTengah[idx] = '|'
			bufBawah[idx] = s2[j-1]
			i--
			j--
		} else if tabelDP[i-1][j] >= tabelDP[i][j-1] {
			bufAtas[idx] = s1[i-1]
			bufTengah[idx] = ' '
			bufBawah[idx] = '-'
			i--
		} else {
			bufAtas[idx] = '-'
			bufTengah[idx] = ' '
			bufBawah[idx] = s2[j-1]
			j--
		}
		idx++
	}

	for i > 0 {
		bufAtas[idx] = s1[i-1]
		bufTengah[idx] = ' '
		bufBawah[idx] = '-'
		i--
		idx++
	}

	for j > 0 {
		bufAtas[idx] = '-'
		bufTengah[idx] = ' '
		bufBawah[idx] = s2[j-1]
		j--
		idx++
	}

	var hasilAtas, hasilTengah, hasilBawah []byte
	for k = idx - 1; k >= 0; k-- {
		hasilAtas = append(hasilAtas, bufAtas[k])
		hasilTengah = append(hasilTengah, bufTengah[k])
		hasilBawah = append(hasilBawah, bufBawah[k])
	}

	*atas = string(hasilAtas)
	*tengah = string(hasilTengah)
	*bawah = string(hasilBawah)
}