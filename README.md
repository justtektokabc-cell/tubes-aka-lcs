# Tubes AKA — Implementasi & Benchmark LCS

Proyek Tugas Besar mata kuliah **Analisis Kompleksitas Algoritma (AKA)** untuk implementasi, penjajaran sekuens, dan benchmark algoritma **Longest Common Subsequence (LCS)** menggunakan bahasa **Go** dengan antarmuka web statis.

## Identitas Anggota
- **Nama / NIM:** Hanif Bajri (`103012500015`) dan Fauzan Rizky Fernanda (`103012500004`)
- **Kelas:** IF-49-10

## Struktur Proyek
- `main.go` — Entry point aplikasi
- `lcs.go` — Implementasi algoritma LCS
- `penjajaran.go` — Logika penjajaran sekuens
- `benchmark.go` — Pengujian performa / benchmark
- `data.go` — Pembacaan dan pengelolaan dataset
- `go.mod` — Definisi modul Go
- `data/` — Dataset pengujian (`data_human.txt`, `data_chimpanzee.txt`, `data_dog.txt`)
- `static/index.html` — Antarmuka web

## Cara Menjalankan
1. Pastikan Go sudah terinstal di komputer.
2. Clone repository ini lalu masuk ke folder proyek:
   ```bash
   git clone https://github.com/justtektokabc-cell/tubes-aka-lcs.git
   cd tubes-aka-lcs
   ```
3. Jalankan program:
   ```bash
   go run .
   ```
4. Buka alamat lokal yang ditampilkan di terminal pada browser.
