package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

type EnergyRecord struct {
	HouseholdID          string
	Date                 string
	EnergyConsumptionKWh float64
	HouseholdSize        int
	AvgTemperatureC      float64
	HasAC                string
	PeakHoursUsageKWh    float64
}

type BenchResult struct {
	IdRumah     string
	UkuranN     int
	RataIterNs  float64
	RataRekNs   float64
	LangkahIter int
	LangkahRek  int
	StatusIter  string
	StatusRek   string
}

// baca CSV, skip header, parse kolom seperlunya
func loadCSV(path string) ([]EnergyRecord, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	if _, err := reader.Read(); err != nil {
		return nil, err
	}

	var data []EnergyRecord
	for {
		baris, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(baris) < 7 {
			continue
		}
		energi, _ := strconv.ParseFloat(strings.TrimSpace(baris[2]), 64)
		jumlahOrang, _ := strconv.Atoi(strings.TrimSpace(baris[3]))
		suhu, _ := strconv.ParseFloat(strings.TrimSpace(baris[4]), 64)
		puncak, _ := strconv.ParseFloat(strings.TrimSpace(baris[6]), 64)

		data = append(data, EnergyRecord{
			HouseholdID:          strings.TrimSpace(baris[0]),
			Date:                 strings.TrimSpace(baris[1]),
			EnergyConsumptionKWh: energi,
			HouseholdSize:        jumlahOrang,
			AvgTemperatureC:      suhu,
			HasAC:                strings.TrimSpace(baris[5]),
			PeakHoursUsageKWh:    puncak,
		})
	}
	return data, nil
}

// ambil baris khusus 1 ID rumah aja
func saringRumah(data []EnergyRecord, idRumah string) []EnergyRecord {
	var hasil []EnergyRecord
	for _, item := range data {
		if item.HouseholdID == idRumah {
			hasil = append(hasil, item)
		}
	}
	return hasil
}

// copy dulu biar slice asli gak keacak, terus sort tanggal naik
func sortByDateAsc(data []EnergyRecord) []EnergyRecord {
	urut := make([]EnergyRecord, len(data))
	copy(urut, data)
	sort.Slice(urut, func(i, j int) bool {
		if urut[i].Date == urut[j].Date {
			return urut[i].HouseholdID < urut[j].HouseholdID
		}
		return urut[i].Date < urut[j].Date
	})
	return urut
}

// ================= BINARY SEARCH ITERATIF (MANUAL) =================

// binary search biasa pakai loop + hitung langkah
func binarySearchIterative(data []EnergyRecord, target string) (int, int) {
	kiri, kanan := 0, len(data)-1
	langkah := 0
	for kiri <= kanan {
		langkah++
		tengah := kiri + (kanan-kiri)/2
		if data[tengah].Date == target {
			return tengah, langkah
		} else if data[tengah].Date < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1, langkah
}

// cari posisi awal tanggal >= target (buat batas bawah range)
func lowerBoundIterative(data []EnergyRecord, target string) (int, int) {
	kiri, kanan := 0, len(data)
	langkah := 0
	for kiri < kanan {
		langkah++
		tengah := kiri + (kanan-kiri)/2
		if data[tengah].Date < target {
			kiri = tengah + 1
		} else {
			kanan = tengah
		}
	}
	return kiri, langkah
}

// cari posisi setelah tanggal <= target (buat batas atas range)
func upperBoundIterative(data []EnergyRecord, target string) (int, int) {
	kiri, kanan := 0, len(data)
	langkah := 0
	for kiri < kanan {
		langkah++
		tengah := kiri + (kanan-kiri)/2
		if data[tengah].Date <= target {
			kiri = tengah + 1
		} else {
			kanan = tengah
		}
	}
	return kiri, langkah
}

// ================= BINARY SEARCH REKURSIF (MANUAL) =================

// versi rekursifnya, tambah guard biar gak nyelonong indeks
func binarySearchRecursive(data []EnergyRecord, target string, kiri, kanan, langkah int) (int, int) {
	if kiri > kanan || kiri < 0 || kanan >= len(data) {
		return -1, langkah
	}
	langkah++
	tengah := kiri + (kanan-kiri)/2
	if data[tengah].Date == target {
		return tengah, langkah
	} else if data[tengah].Date < target {
		return binarySearchRecursive(data, target, tengah+1, kanan, langkah)
	}
	return binarySearchRecursive(data, target, kiri, tengah-1, langkah)
}

// lower bound rekursif
func lowerBoundRecursive(data []EnergyRecord, target string, kiri, kanan, langkah int) (int, int) {
	if kiri >= kanan {
		return kiri, langkah
	}
	langkah++
	tengah := kiri + (kanan-kiri)/2
	if data[tengah].Date < target {
		return lowerBoundRecursive(data, target, tengah+1, kanan, langkah)
	}
	return lowerBoundRecursive(data, target, kiri, tengah, langkah)
}

// upper bound rekursif
func upperBoundRecursive(data []EnergyRecord, target string, kiri, kanan, langkah int) (int, int) {
	if kiri >= kanan {
		return kiri, langkah
	}
	langkah++
	tengah := kiri + (kanan-kiri)/2
	if data[tengah].Date <= target {
		return upperBoundRecursive(data, target, tengah+1, kanan, langkah)
	}
	return upperBoundRecursive(data, target, kiri, tengah, langkah)
}

// potong data rumah ukuran n; kalau n lebih banyak dari data asli, tambah tanggal dummy biar bisa diuji
func ambilPotonganRumah(dataRumah []EnergyRecord, n int) ([]EnergyRecord, bool) {
	if n <= 0 || len(dataRumah) == 0 {
		return nil, false
	}
	if n <= len(dataRumah) {
		potongan := make([]EnergyRecord, n)
		copy(potongan, dataRumah[:n])
		return potongan, false
	}
	hasil := make([]EnergyRecord, n)
	copy(hasil, dataRumah)
	mulai := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	contoh := dataRumah[len(dataRumah)-1]
	for i := len(dataRumah); i < n; i++ {
		item := contoh
		item.Date = mulai.AddDate(0, 0, i-len(dataRumah)).Format("2006-01-02")
		hasil[i] = item
	}
	return hasil, true
}

// nge-bench iteratif vs rekursif per ukuran N, ambil rata-rata ns-nya
func runBenchmark(idRumah string, dataRumah []EnergyRecord, ukuran []int, target string, ulang int, mode string) []BenchResult {
	hasil := make([]BenchResult, 0, len(ukuran))

	for _, n := range ukuran {
		potongan, _ := ambilPotonganRumah(dataRumah, n)
		if len(potongan) == 0 {
			continue
		}

		var rataIter, rataRek float64
		var langkahIter, langkahRek int
		statusIter := "-"
		statusRek := "-"

		if mode == "iter" || mode == "both" {
			var idx int
			mulai := time.Now()
			for r := 0; r < ulang; r++ {
				idx, langkahIter = binarySearchIterative(potongan, target)
			}
			rataIter = float64(time.Since(mulai).Nanoseconds()) / float64(ulang)
			if idx >= 0 {
				statusIter = fmt.Sprintf("Found@%d", idx)
			} else {
				statusIter = "NotFound"
			}
		}

		if mode == "rec" || mode == "both" {
			var idx int
			mulai := time.Now()
			for r := 0; r < ulang; r++ {
				idx, langkahRek = binarySearchRecursive(potongan, target, 0, len(potongan)-1, 0)
			}
			rataRek = float64(time.Since(mulai).Nanoseconds()) / float64(ulang)
			if idx >= 0 {
				statusRek = fmt.Sprintf("Found@%d", idx)
			} else {
				statusRek = "NotFound"
			}
		}

		hasil = append(hasil, BenchResult{
			IdRumah:     idRumah,
			UkuranN:     n,
			RataIterNs:  rataIter,
			RataRekNs:   rataRek,
			LangkahIter: langkahIter,
			LangkahRek:  langkahRek,
			StatusIter:  statusIter,
			StatusRek:   statusRek,
		})
	}
	return hasil
}

// cetak tabel hasil bench di terminal
func printComparisonTable(hasil []BenchResult, mode string) {
	fmt.Println("\n==================== TABEL PERBANDINGAN RUNNING TIME ====================")
	fmt.Printf("%-10s | %-15s | %-15s | %-10s | %-10s | %-11s | %-11s\n",
		"Size (N)", "Iteratif (ns)", "Rekursif (ns)", "Step Iter", "Step Rec", "Status Iter", "Status Rec")
	fmt.Println(strings.Repeat("-", 98))

	for _, r := range hasil {
		teksIter := "-"
		teksRek := "-"
		if mode == "iter" || mode == "both" {
			teksIter = fmt.Sprintf("%.2f", r.RataIterNs)
		}
		if mode == "rec" || mode == "both" {
			teksRek = fmt.Sprintf("%.2f", r.RataRekNs)
		}
		fmt.Printf("%-10d | %-15s | %-15s | %-10d | %-10d | %-11s | %-11s\n",
			r.UkuranN, teksIter, teksRek, r.LangkahIter, r.LangkahRek, r.StatusIter, r.StatusRek)
	}
	fmt.Println("==========================================================================")
}

// grafik bar kasar di terminal buat cek cepat
func printAsciiChart(hasil []BenchResult, mode string) {
	fmt.Println("\n==================== GRAFIK RUNNING TIME (ASCII) ====================")
	maks := 1.0
	for _, r := range hasil {
		if (mode == "iter" || mode == "both") && r.RataIterNs > maks {
			maks = r.RataIterNs
		}
		if (mode == "rec" || mode == "both") && r.RataRekNs > maks {
			maks = r.RataRekNs
		}
	}

	const lebar = 35
	for _, r := range hasil {
		fmt.Printf("N = %-6d\n", r.UkuranN)
		if mode == "iter" || mode == "both" {
			blok := int((r.RataIterNs / maks) * float64(lebar))
			if blok == 0 && r.RataIterNs > 0 {
				blok = 1
			}
			fmt.Printf("  Iteratif : %s (%.1f ns)\n", strings.Repeat("#", blok), r.RataIterNs)
		}
		if mode == "rec" || mode == "both" {
			blok := int((r.RataRekNs / maks) * float64(lebar))
			if blok == 0 && r.RataRekNs > 0 {
				blok = 1
			}
			fmt.Printf("  Rekursif : %s (%.1f ns)\n", strings.Repeat("*", blok), r.RataRekNs)
		}
	}
	fmt.Println("======================================================================")
}

// save hasil bench ke CSV buat bahan laporan/grafik
func exportCSV(namaFile string, hasil []BenchResult) error {
	file, err := os.Create(namaFile)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	_ = writer.Write([]string{"Household_ID", "Input_Size_N", "Iterative_Avg_ns", "Recursive_Avg_ns", "Iter_Steps", "Rec_Steps", "Iter_Status", "Rec_Status"})
	for _, r := range hasil {
		_ = writer.Write([]string{
			r.IdRumah,
			strconv.Itoa(r.UkuranN),
			fmt.Sprintf("%.4f", r.RataIterNs),
			fmt.Sprintf("%.4f", r.RataRekNs),
			strconv.Itoa(r.LangkahIter),
			strconv.Itoa(r.LangkahRek),
			r.StatusIter,
			r.StatusRek,
		})
	}
	return nil
}

// mode cari per ID rumah: bisa tanggal pas atau rentang tanggal
func querySingleHousehold(data []EnergyRecord, reader *bufio.Reader) (string, []EnergyRecord, bool) {
	fmt.Print("Masukkan Household_ID (contoh: H00001): ")
	idRumah, _ := reader.ReadString('\n')
	idRumah = strings.TrimSpace(idRumah)

	tersaring := saringRumah(data, idRumah)
	if len(tersaring) == 0 {
		fmt.Printf("Data untuk Household_ID '%s' tidak ditemukan.\n", idRumah)
		return "", nil, false
	}

	urut := sortByDateAsc(tersaring)
	fmt.Printf("\nDitemukan %d record untuk %s (terurut berdasarkan Date):\n", len(urut), idRumah)
	for i, item := range urut {
		fmt.Printf("  [%d] %s | %.2f kWh | Size:%d | Temp:%.1fC | AC:%s | Peak:%.2f kWh\n",
			i, item.Date, item.EnergyConsumptionKWh, item.HouseholdSize, item.AvgTemperatureC, item.HasAC, item.PeakHoursUsageKWh)
	}

	fmt.Println("\nPilih jenis pencarian:")
	fmt.Println("1. Tanggal spesifik (Iteratif vs Rekursif)")
	fmt.Println("2. Rentang tanggal [StartDate .. EndDate] (Iteratif vs Rekursif)")
	fmt.Print("Pilihan: ")
	pilih, _ := reader.ReadString('\n')
	pilih = strings.TrimSpace(pilih)

	if pilih == "1" {
		fmt.Print("Masukkan tanggal target (YYYY-MM-DD, contoh: 2025-04-04): ")
		target, _ := reader.ReadString('\n')
		target = strings.TrimSpace(target)

		idxIter, langkahIter := binarySearchIterative(urut, target)
		idxRek, langkahRek := binarySearchRecursive(urut, target, 0, len(urut)-1, 0)

		fmt.Printf("Hasil Iteratif : index=%d, langkah=%d\n", idxIter, langkahIter)
		fmt.Printf("Hasil Rekursif : index=%d, langkah=%d\n", idxRek, langkahRek)
		if idxIter >= 0 {
			item := urut[idxIter]
			fmt.Printf("Record ditemukan: %s | %.2f kWh | Temp %.1f°C | AC: %s\n",
				item.Date, item.EnergyConsumptionKWh, item.AvgTemperatureC, item.HasAC)
		} else {
			fmt.Println("Record pada tanggal tersebut tidak ditemukan.")
		}
	} else if pilih == "2" {
		fmt.Print("Tanggal mulai (YYYY-MM-DD): ")
		tglMulai, _ := reader.ReadString('\n')
		tglMulai = strings.TrimSpace(tglMulai)

		fmt.Print("Tanggal akhir (YYYY-MM-DD): ")
		tglAkhir, _ := reader.ReadString('\n')
		tglAkhir = strings.TrimSpace(tglAkhir)

		bawahIter, langkahBawahIter := lowerBoundIterative(urut, tglMulai)
		atasIter, langkahAtasIter := upperBoundIterative(urut, tglAkhir)
		bawahRek, langkahBawahRek := lowerBoundRecursive(urut, tglMulai, 0, len(urut), 0)
		atasRek, langkahAtasRek := upperBoundRecursive(urut, tglAkhir, 0, len(urut), 0)

		fmt.Printf("Rentang Iteratif [%d..%d) (steps: %d+%d) | Rentang Rekursif [%d..%d) (steps: %d+%d)\n",
			bawahIter, atasIter, langkahBawahIter, langkahAtasIter, bawahRek, atasRek, langkahBawahRek, langkahAtasRek)
		if bawahIter >= atasIter {
			fmt.Println("Tidak ada record dalam rentang tanggal tersebut.")
			return idRumah, urut, true
		}
		for i := bawahIter; i < atasIter; i++ {
			item := urut[i]
			fmt.Printf("  %s -> %.2f kWh (Peak: %.2f kWh, AC: %s)\n",
				item.Date, item.EnergyConsumptionKWh, item.PeakHoursUsageKWh, item.HasAC)
		}
	}
	return idRumah, urut, true
}

// bikin PNG grafik garis; pakaiLog2 biar kelihatan kalau nempel O(log n)
func savePlot(hasil []BenchResult, mode, namaFile string, pakaiLog2 bool) error {
	p := plot.New()
	p.Title.Text = "Running Time Binary Search: Iteratif vs Rekursif"
	p.Y.Label.Text = "Waktu rata-rata per pencarian (ns)"
	if pakaiLog2 {
		p.X.Label.Text = "log2(n+1)"
	} else {
		p.X.Label.Text = "Ukuran input (n)"
	}
	p.Legend.Top = true

	sumbuX := func(n int) float64 {
		if pakaiLog2 {
			return math.Log2(float64(n) + 1)
		}
		return float64(n)
	}

	var seri []interface{}
	if mode == "iter" || mode == "both" {
		titik := make(plotter.XYs, len(hasil))
		for i, r := range hasil {
			titik[i].X = sumbuX(r.UkuranN)
			titik[i].Y = r.RataIterNs
		}
		seri = append(seri, "Iteratif", titik)
	}
	if mode == "rec" || mode == "both" {
		titik := make(plotter.XYs, len(hasil))
		for i, r := range hasil {
			titik[i].X = sumbuX(r.UkuranN)
			titik[i].Y = r.RataRekNs
		}
		seri = append(seri, "Rekursif", titik)
	}
	if err := plotutil.AddLinePoints(p, seri...); err != nil {
		return err
	}
	return p.Save(9*vg.Inch, 5*vg.Inch, namaFile)
}

// parsing input N dari user, kalau kosong pakai default
func parseSizesInput(mentah string) []int {
	pecahan := strings.Split(mentah, ",")
	var ukuran []int
	for _, bagian := range pecahan {
		nilai, err := strconv.Atoi(strings.TrimSpace(bagian))
		if err == nil && nilai > 0 {
			ukuran = append(ukuran, nilai)
		}
	}
	if len(ukuran) == 0 {
		return []int{1, 10, 20, 50, 100, 250, 500, 1000}
	}
	return ukuran
}

// entry point CLI
func main() {
	pathCSV := "household_energy_consumption.csv"
	data, err := loadCSV(pathCSV)
	if err != nil {
		fmt.Printf("Gagal membaca '%s': %v\n", pathCSV, err)
		return
	}

	reader := bufio.NewReader(os.Stdin)
	var idAktif string
	var dataAktif []EnergyRecord

	for {
		fmt.Println("\n=======================================================")
		fmt.Println(" SMART HOUSEHOLD ENERGY - BINARY SEARCH ANALYZER")
		fmt.Printf(" Dataset: %s (%d record)\n", pathCSV, len(data))
		if idAktif != "" {
			fmt.Printf(" Household aktif: %s (%d record terurut Date)\n", idAktif, len(dataAktif))
		}
		fmt.Println("=======================================================")
		fmt.Println("1. Cari record per Household_ID (tanggal / rentang tanggal)")
		fmt.Println("2. Benchmark & Bandingkan Running Time (Iteratif vs Rekursif)")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")

		menu, _ := reader.ReadString('\n')
		menu = strings.TrimSpace(menu)

		switch menu {
		case "1":
			if id, urut, ok := querySingleHousehold(data, reader); ok {
				idAktif = id
				dataAktif = urut
			}
		case "2":
			fmt.Print("Masukkan Household_ID untuk benchmark (Enter untuk pakai aktif / H00001): ")
			inputID, _ := reader.ReadString('\n')
			inputID = strings.TrimSpace(inputID)
			if inputID == "" {
				if idAktif != "" {
					inputID = idAktif
				} else {
					inputID = "H00001"
				}
			}
			tersaring := saringRumah(data, inputID)
			if len(tersaring) == 0 {
				fmt.Printf("Data untuk Household_ID '%s' tidak ditemukan.\n", inputID)
				continue
			}
			urut := sortByDateAsc(tersaring)
			idAktif = inputID
			dataAktif = urut

			fmt.Println("\nPilih algoritma:")
			fmt.Println("a. Iteratif saja")
			fmt.Println("b. Rekursif saja")
			fmt.Println("c. Keduanya (Iteratif vs Rekursif)")
			fmt.Print("Pilihan [a/b/c]: ")
			pilihAlg, _ := reader.ReadString('\n')
			pilihAlg = strings.TrimSpace(strings.ToLower(pilihAlg))

			mode := "both"
			if pilihAlg == "a" {
				mode = "iter"
			} else if pilihAlg == "b" {
				mode = "rec"
			}

			fmt.Print("Masukkan ukuran input N pisahkan koma (Enter untuk default 1,10,20,50,100,250,500,1000): ")
			inputUkuran, _ := reader.ReadString('\n')
			inputUkuran = strings.TrimSpace(inputUkuran)
			ukuran := parseSizesInput(inputUkuran)

			fmt.Print("Tanggal target uji (YYYY-MM-DD, Enter untuk '2099-12-31' worst-case): ")
			targetTgl, _ := reader.ReadString('\n')
			targetTgl = strings.TrimSpace(targetTgl)
			if targetTgl == "" {
				targetTgl = "2099-12-31"
			}

			ulang := 10000
			hasil := runBenchmark(idAktif, dataAktif, ukuran, targetTgl, ulang, mode)
			printComparisonTable(hasil, mode)
			printAsciiChart(hasil, mode)

			if err := exportCSV("benchmark_results.csv", hasil); err == nil {
				fmt.Println("Data benchmark tersimpan ke 'benchmark_results.csv'.")
			}
			if err := savePlot(hasil, mode, "grafik_running_time.png", false); err == nil {
				fmt.Println("Grafik tersimpan ke 'grafik_running_time.png'.")
			} else {
				fmt.Println("Gagal membuat grafik:", err)
			}
			if err := savePlot(hasil, mode, "grafik_running_time_log2.png", true); err == nil {
				fmt.Println("Grafik tersimpan ke 'grafik_running_time_log2.png'.")
			}
		case "0":
			fmt.Println("Program selesai.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
