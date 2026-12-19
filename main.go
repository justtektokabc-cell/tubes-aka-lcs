package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

type InfoDataset struct {
	PanjangHuman      int `json:"panjangHuman"`
	PanjangChimpanzee int `json:"panjangChimpanzee"`
	PanjangDog        int `json:"panjangDog"`
	BatasIteratif     int `json:"batasIteratif"`
	BatasRekursif     int `json:"batasRekursif"`
	BatasPenjajaran   int `json:"batasPenjajaran"`
}

func kirimJSON(w http.ResponseWriter, data interface{}) {
	var bytesJSON []byte
	var err error

	w.Header().Set("Content-Type", "application/json")
	bytesJSON, err = json.Marshal(data)
	if err != nil {
		http.Error(w, "Gagal membentuk JSON", http.StatusInternalServerError)
		return
	}
	w.Write(bytesJSON)
}

// cariFileIndex mencari lokasi index.html secara fleksibel (antisipasi ekstensi .txt tersembunyi di Windows)
func cariFileIndex() string {
	kandidat := []string{
		"static/index.html",
		"static/index.html.txt",
		"index.html",
		"index.html.txt",
	}
	for _, path := range kandidat {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}

func handlerIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	pathIndex := cariFileIndex()
	if pathIndex == "" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintln(w, "404: File static/index.html belum ditemukan di laptop server.")
		fmt.Fprintln(w, "Silakan buat/simpan kode HTML ke dalam subfolder 'static/index.html' di dalam folder proyek.")
		return
	}
	http.ServeFile(w, r, pathIndex)
}

func handlerInfo(w http.ResponseWriter, r *http.Request) {
	var info InfoDataset
	info.PanjangHuman = len(dnaHuman)
	info.PanjangChimpanzee = len(dnaChimpanzee)
	info.PanjangDog = len(dnaDog)
	info.BatasIteratif = BatasIteratif
	info.BatasRekursif = BatasRekursif
	info.BatasPenjajaran = BatasPenjajaran

	kirimJSON(w, info)
}

func handlerHitung(w http.ResponseWriter, r *http.Request) {
	var modeInput, pasangan, s1Manual, s2Manual, nStr, mStr, modeAlgo string
	var n, m int
	var pakaiDefaultN, pakaiDefaultM bool
	var errN, errM error
	var hasil HasilBenchmark

	modeInput = r.FormValue("modeInput")
	pasangan = r.FormValue("pasangan")
	s1Manual = r.FormValue("s1Manual")
	s2Manual = r.FormValue("s2Manual")
	nStr = r.FormValue("n")
	mStr = r.FormValue("m")
	modeAlgo = r.FormValue("modeAlgo")

	if nStr == "" {
		if modeInput == "manual" {
			pakaiDefaultN = true
		} else {
			hasil.Berhasil = false
			hasil.PesanError = "Kolom n tidak boleh kosong pada mode Data Genetik."
			kirimJSON(w, hasil)
			return
		}
	} else {
		n, errN = strconv.Atoi(nStr)
		if errN != nil {
			hasil.Berhasil = false
			hasil.PesanError = "Nilai n harus berupa bilangan bulat."
			kirimJSON(w, hasil)
			return
		}
	}

	if mStr == "" {
		if modeInput == "manual" {
			pakaiDefaultM = true
		} else {
			hasil.Berhasil = false
			hasil.PesanError = "Kolom m tidak boleh kosong pada mode Data Genetik."
			kirimJSON(w, hasil)
			return
		}
	} else {
		m, errM = strconv.Atoi(mStr)
		if errM != nil {
			hasil.Berhasil = false
			hasil.PesanError = "Nilai m harus berupa bilangan bulat."
			kirimJSON(w, hasil)
			return
		}
	}

	hasil = jalankanBenchmarkPerN(modeInput, pasangan, s1Manual, s2Manual, n, m, pakaiDefaultN, pakaiDefaultM, modeAlgo)
	kirimJSON(w, hasil)
}

func handlerPenjajaran(w http.ResponseWriter, r *http.Request) {
	var modeInput, pasangan, s1Manual, s2Manual, kStr string
	var k int
	var errK error
	var hasil HasilPenjajaran

	modeInput = r.FormValue("modeInput")
	pasangan = r.FormValue("pasangan")
	s1Manual = r.FormValue("s1Manual")
	s2Manual = r.FormValue("s2Manual")
	kStr = r.FormValue("k")

	if kStr == "" {
		k = 100
	} else {
		k, errK = strconv.Atoi(kStr)
		if errK != nil {
			hasil.Berhasil = false
			hasil.PesanError = "Nilai K harus berupa bilangan bulat (1 sampai 300)."
			kirimJSON(w, hasil)
			return
		}
	}

	hasil = prosesPenjajaran(modeInput, pasangan, s1Manual, s2Manual, k)
	kirimJSON(w, hasil)
}

func main() {
	muatDNA()

	dirSekarang, _ := os.Getwd()
	fmt.Println("Folder aktif sekarang :", dirSekarang)

	pathIndex := cariFileIndex()
	if pathIndex == "" {
		fmt.Println("PERINGATAN KRITIS: File 'static/index.html' TIDAK DITEMUKAN!")
		fmt.Println("Pastikan file HTML sudah disimpan di dalam subfolder 'static/index.html'.")
	} else {
		fmt.Println("File halaman utama    :", pathIndex)
	}

	http.HandleFunc("/", handlerIndex)
	http.Handle("/static/", http.FileServer(http.Dir(".")))
	http.HandleFunc("/info", handlerInfo)
	http.HandleFunc("/hitung", handlerHitung)
	http.HandleFunc("/penjajaran", handlerPenjajaran)

	fmt.Println("Server Web Tubes AKA (LCS DNA) berjalan!")
	fmt.Println("Akses di laptop ini : http://localhost:8081")
	fmt.Println("Akses dari device lain (1 Wi-Fi): http://<IP-LAPTOP-ANDA>:8081")

	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		fmt.Println("Gagal menjalankan server HTTP:", err)
	}
}
