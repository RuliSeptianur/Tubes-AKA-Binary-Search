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
	Date                 string // Format YYYY-MM-DD (urutan leksikografis == urutan kronologis)
	EnergyConsumptionKWh float64
	HouseholdSize        int
	AvgTemperatureC      float64
	HasAC                string
	PeakHoursUsageKWh    float64
}

type BenchResult struct {
	InputSize   int
	IterAvgNs   float64
	RecAvgNs    float64
	IterSteps   int
	RecSteps    int
	FoundStatus string
}

func loadCSV(path string) ([]EnergyRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		return nil, err
	}
	_ = header

	var records []EnergyRecord
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(row) < 7 {
			continue
		}
		energy, _ := strconv.ParseFloat(strings.TrimSpace(row[2]), 64)
		size, _ := strconv.Atoi(strings.TrimSpace(row[3]))
		temp, _ := strconv.ParseFloat(strings.TrimSpace(row[4]), 64)
		peak, _ := strconv.ParseFloat(strings.TrimSpace(row[6]), 64)

		records = append(records, EnergyRecord{
			HouseholdID:          strings.TrimSpace(row[0]),
			Date:                 strings.TrimSpace(row[1]),
			EnergyConsumptionKWh: energy,
			HouseholdSize:        size,
			AvgTemperatureC:      temp,
			HasAC:                strings.TrimSpace(row[5]),
			PeakHoursUsageKWh:    peak,
		})
	}
	return records, nil
}

// Mengurutkan slice berdasarkan Date ascending (bukan binary search library)
func sortByDateAsc(data []EnergyRecord) []EnergyRecord {
	sorted := make([]EnergyRecord, len(data))
	copy(sorted, data)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Date < sorted[j].Date
	})
	return sorted
}

// ================= BINARY SEARCH ITERATIF (MANUAL) =================

func binarySearchIterative(arr []EnergyRecord, targetDate string) (int, int) {
	lo := 0
	hi := len(arr) - 1
	steps := 0

	for lo <= hi {
		steps++
		mid := lo + (hi-lo)/2
		if arr[mid].Date == targetDate {
			return mid, steps
		} else if arr[mid].Date < targetDate {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return -1, steps
}

// Lower bound iteratif: indeks pertama dengan Date >= targetDate
func lowerBoundIterative(arr []EnergyRecord, targetDate string) int {
	lo := 0
	hi := len(arr)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if arr[mid].Date < targetDate {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// Upper bound iteratif: indeks pertama dengan Date > targetDate
func upperBoundIterative(arr []EnergyRecord, targetDate string) int {
	lo := 0
	hi := len(arr)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if arr[mid].Date <= targetDate {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// ================= BINARY SEARCH REKURSIF (MANUAL) =================

func binarySearchRecursive(arr []EnergyRecord, targetDate string, lo int, hi int, steps int) (int, int) {
	if lo > hi {
		return -1, steps
	}
	steps++
	mid := lo + (hi-lo)/2
	if arr[mid].Date == targetDate {
		return mid, steps
	} else if arr[mid].Date < targetDate {
		return binarySearchRecursive(arr, targetDate, mid+1, hi, steps)
	}
	return binarySearchRecursive(arr, targetDate, lo, mid-1, steps)
}

func lowerBoundRecursive(arr []EnergyRecord, targetDate string, lo int, hi int) int {
	if lo >= hi {
		return lo
	}
	mid := lo + (hi-lo)/2
	if arr[mid].Date < targetDate {
		return lowerBoundRecursive(arr, targetDate, mid+1, hi)
	}
	return lowerBoundRecursive(arr, targetDate, lo, mid)
}

func upperBoundRecursive(arr []EnergyRecord, targetDate string, lo int, hi int) int {
	if lo >= hi {
		return lo
	}
	mid := lo + (hi-lo)/2
	if arr[mid].Date <= targetDate {
		return upperBoundRecursive(arr, targetDate, mid+1, hi)
	}
	return upperBoundRecursive(arr, targetDate, lo, mid)
}

// Menyiapkan slice berukuran n dari dataset yang sudah diurutkan berdasarkan Date
func buildSortedSliceOfSize(allSorted []EnergyRecord, n int) []EnergyRecord {
	if n <= 0 {
		return nil
	}
	if n <= len(allSorted) {
		sub := make([]EnergyRecord, n)
		copy(sub, allSorted[:n])
		return sub
	}
	// Jika n melebihi total baris CSV, bentuk rentang tanggal sintetik terurut
	out := make([]EnergyRecord, n)
	base := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	template := allSorted[0]
	for i := 0; i < n; i++ {
		rec := template
		rec.Date = base.AddDate(0, 0, i).Format("2006-01-02")
		out[i] = rec
	}
	return out
}

func runBenchmark(allSorted []EnergyRecord, sizes []int, targetDate string, repeat int, mode string) []BenchResult {
	results := make([]BenchResult, 0, len(sizes))

	for _, n := range sizes {
		sub := buildSortedSliceOfSize(allSorted, n)
		var iterAvg, recAvg float64
		var iterSteps, recSteps int
		var idx int
		var status string

		if mode == "iter" || mode == "both" {
			start := time.Now()
			for r := 0; r < repeat; r++ {
				idx, iterSteps = binarySearchIterative(sub, targetDate)
			}
			elapsed := time.Since(start).Nanoseconds()
			iterAvg = float64(elapsed) / float64(repeat)
			if idx >= 0 {
				status = fmt.Sprintf("Found@%d", idx)
			} else {
				status = "NotFound"
			}
		}

		if mode == "rec" || mode == "both" {
			start := time.Now()
			for r := 0; r < repeat; r++ {
				idx, recSteps = binarySearchRecursive(sub, targetDate, 0, len(sub)-1, 0)
			}
			elapsed := time.Since(start).Nanoseconds()
			recAvg = float64(elapsed) / float64(repeat)
			if idx >= 0 {
				status = fmt.Sprintf("Found@%d", idx)
			} else {
				status = "NotFound"
			}
		}

		results = append(results, BenchResult{
			InputSize:   n,
			IterAvgNs:   iterAvg,
			RecAvgNs:    recAvg,
			IterSteps:   iterSteps,
			RecSteps:    recSteps,
			FoundStatus: status,
		})
	}
	return results
}

func printComparisonTable(results []BenchResult, mode string) {
	fmt.Println("\n==================== TABEL PERBANDINGAN RUNNING TIME ====================")
	fmt.Printf("%-10s | %-15s | %-15s | %-10s | %-10s | %-12s\n",
		"Size (N)", "Iteratif (ns)", "Rekursif (ns)", "Step Iter", "Step Rec", "Status")
	fmt.Println(strings.Repeat("-", 82))

	for _, r := range results {
		iterStr := "-"
		recStr := "-"
		if mode == "iter" || mode == "both" {
			iterStr = fmt.Sprintf("%.2f", r.IterAvgNs)
		}
		if mode == "rec" || mode == "both" {
			recStr = fmt.Sprintf("%.2f", r.RecAvgNs)
		}
		fmt.Printf("%-10d | %-15s | %-15s | %-10d | %-10d | %-12s\n",
			r.InputSize, iterStr, recStr, r.IterSteps, r.RecSteps, r.FoundStatus)
	}
	fmt.Println("========================================================================")
}

func printAsciiChart(results []BenchResult, mode string) {
	fmt.Println("\n==================== GRAFIK RUNNING TIME (ASCII) ====================")
	maxVal := 1.0
	for _, r := range results {
		if (mode == "iter" || mode == "both") && r.IterAvgNs > maxVal {
			maxVal = r.IterAvgNs
		}
		if (mode == "rec" || mode == "both") && r.RecAvgNs > maxVal {
			maxVal = r.RecAvgNs
		}
	}

	const barWidth = 35
	for _, r := range results {
		fmt.Printf("N = %-6d\n", r.InputSize)
		if mode == "iter" || mode == "both" {
			blocks := int((r.IterAvgNs / maxVal) * float64(barWidth))
			if blocks == 0 && r.IterAvgNs > 0 {
				blocks = 1
			}
			fmt.Printf("  Iteratif : %s (%.1f ns)\n", strings.Repeat("#", blocks), r.IterAvgNs)
		}
		if mode == "rec" || mode == "both" {
			blocks := int((r.RecAvgNs / maxVal) * float64(barWidth))
			if blocks == 0 && r.RecAvgNs > 0 {
				blocks = 1
			}
			fmt.Printf("  Rekursif : %s (%.1f ns)\n", strings.Repeat("*", blocks), r.RecAvgNs)
		}
	}
	fmt.Println("======================================================================")
}

func exportCSV(filename string, results []BenchResult) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	_ = w.Write([]string{"Input_Size_N", "Iterative_Avg_ns", "Recursive_Avg_ns", "Iter_Steps", "Rec_Steps", "Status"})
	for _, r := range results {
		_ = w.Write([]string{
			strconv.Itoa(r.InputSize),
			fmt.Sprintf("%.4f", r.IterAvgNs),
			fmt.Sprintf("%.4f", r.RecAvgNs),
			strconv.Itoa(r.IterSteps),
			strconv.Itoa(r.RecSteps),
			r.FoundStatus,
		})
	}
	return nil
}

func querySingleHousehold(records []EnergyRecord, reader *bufio.Reader) {
	fmt.Print("Masukkan Household_ID (contoh: H00001): ")
	hid, _ := reader.ReadString('\n')
	hid = strings.TrimSpace(hid)

	var filtered []EnergyRecord
	for _, rec := range records {
		if rec.HouseholdID == hid {
			filtered = append(filtered, rec)
		}
	}
	if len(filtered) == 0 {
		fmt.Printf("Data untuk Household_ID '%s' tidak ditemukan.\n", hid)
		return
	}

	sorted := sortByDateAsc(filtered)
	fmt.Printf("\nDitemukan %d record untuk %s (terurut berdasarkan Date):\n", len(sorted), hid)
	for i, rec := range sorted {
		fmt.Printf("  [%d] %s | %.2f kWh | Size:%d | Temp:%.1fC | AC:%s | Peak:%.2f kWh\n",
			i, rec.Date, rec.EnergyConsumptionKWh, rec.HouseholdSize, rec.AvgTemperatureC, rec.HasAC, rec.PeakHoursUsageKWh)
	}

	fmt.Println("\nPilih jenis pencarian:")
	fmt.Println("1. Tanggal spesifik (Iteratif vs Rekursif)")
	fmt.Println("2. Rentang tanggal [StartDate .. EndDate] (Iteratif vs Rekursif)")
	fmt.Print("Pilihan: ")
	subChoice, _ := reader.ReadString('\n')
	subChoice = strings.TrimSpace(subChoice)

	if subChoice == "1" {
		fmt.Print("Masukkan tanggal target (YYYY-MM-DD, contoh: 2025-04-04): ")
		target, _ := reader.ReadString('\n')
		target = strings.TrimSpace(target)

		idxIter, stepsIter := binarySearchIterative(sorted, target)
		idxRec, stepsRec := binarySearchRecursive(sorted, target, 0, len(sorted)-1, 0)

		fmt.Printf("Hasil Iteratif : index=%d, langkah=%d\n", idxIter, stepsIter)
		fmt.Printf("Hasil Rekursif : index=%d, langkah=%d\n", idxRec, stepsRec)
		if idxIter >= 0 {
			rec := sorted[idxIter]
			fmt.Printf("Record ditemukan: %s | %.2f kWh | Temp %.1f°C | AC: %s\n",
				rec.Date, rec.EnergyConsumptionKWh, rec.AvgTemperatureC, rec.HasAC)
		} else {
			fmt.Println("Record pada tanggal tersebut tidak ditemukan.")
		}
	} else if subChoice == "2" {
		fmt.Print("Tanggal mulai (YYYY-MM-DD): ")
		startD, _ := reader.ReadString('\n')
		startD = strings.TrimSpace(startD)

		fmt.Print("Tanggal akhir (YYYY-MM-DD): ")
		endD, _ := reader.ReadString('\n')
		endD = strings.TrimSpace(endD)

		lIter := lowerBoundIterative(sorted, startD)
		uIter := upperBoundIterative(sorted, endD)
		lRec := lowerBoundRecursive(sorted, startD, 0, len(sorted))
		uRec := upperBoundRecursive(sorted, endD, 0, len(sorted))

		fmt.Printf("Rentang Iteratif [%d..%d) | Rentang Rekursif [%d..%d)\n", lIter, uIter, lRec, uRec)
		if lIter >= uIter {
			fmt.Println("Tidak ada record dalam rentang tanggal tersebut.")
			return
		}
		for i := lIter; i < uIter; i++ {
			rec := sorted[i]
			fmt.Printf("  %s -> %.2f kWh (Peak: %.2f kWh, AC: %s)\n",
				rec.Date, rec.EnergyConsumptionKWh, rec.PeakHoursUsageKWh, rec.HasAC)
		}
	}
}

// savePlot membuat grafik garis PNG (pustaka gonum/plot, murni Go).
// useLog2 = true -> sumbu X memakai log2(n+1); garis lurus berarti O(log n).
func savePlot(results []BenchResult, mode, filename string, useLog2 bool) error {
	p := plot.New()
	p.Title.Text = "Running Time Binary Search: Iteratif vs Rekursif"
	p.Y.Label.Text = "Waktu rata-rata per pencarian (ns)"
	if useLog2 {
		p.X.Label.Text = "log2(n+1)"
	} else {
		p.X.Label.Text = "Ukuran input (n)"
	}
	p.Legend.Top = true

	xval := func(n int) float64 {
		if useLog2 {
			return math.Log2(float64(n) + 1)
		}
		return float64(n)
	}

	var args []interface{}
	if mode == "iter" || mode == "both" {
		pts := make(plotter.XYs, len(results))
		for i, r := range results {
			pts[i].X = xval(r.InputSize)
			pts[i].Y = r.IterAvgNs
		}
		args = append(args, "Iteratif", pts)
	}
	if mode == "rec" || mode == "both" {
		pts := make(plotter.XYs, len(results))
		for i, r := range results {
			pts[i].X = xval(r.InputSize)
			pts[i].Y = r.RecAvgNs
		}
		args = append(args, "Rekursif", pts)
	}
	if err := plotutil.AddLinePoints(p, args...); err != nil {
		return err
	}
	return p.Save(9*vg.Inch, 5*vg.Inch, filename)
}

func parseSizesInput(raw string) []int {
	parts := strings.Split(raw, ",")
	var sizes []int
	for _, p := range parts {
		v, err := strconv.Atoi(strings.TrimSpace(p))
		if err == nil && v > 0 {
			sizes = append(sizes, v)
		}
	}
	if len(sizes) == 0 {
		return []int{1, 10, 20, 50, 100, 250, 500, 1000}
	}
	return sizes
}

func main() {
	csvPath := "household_energy_consumption.csv"
	records, err := loadCSV(csvPath)
	if err != nil {
		fmt.Printf("Gagal membaca '%s': %v\n", csvPath, err)
		return
	}
	globalSorted := sortByDateAsc(records)

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n=======================================================")
		fmt.Println(" SMART HOUSEHOLD ENERGY - BINARY SEARCH ANALYZER")
		fmt.Printf(" Dataset dimuat: %d record terurut berdasarkan Date\n", len(globalSorted))
		fmt.Println("=======================================================")
		fmt.Println("1. Cari record per Household_ID (tanggal / rentang tanggal)")
		fmt.Println("2. Benchmark & Bandingkan Running Time (Iteratif vs Rekursif)")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")

		menu, _ := reader.ReadString('\n')
		menu = strings.TrimSpace(menu)

		switch menu {
		case "1":
			querySingleHousehold(records, reader)
		case "2":
			fmt.Println("\nPilih algoritma:")
			fmt.Println("a. Iteratif saja")
			fmt.Println("b. Rekursif saja")
			fmt.Println("c. Keduanya (Iteratif vs Rekursif)")
			fmt.Print("Pilihan [a/b/c]: ")
			algChoice, _ := reader.ReadString('\n')
			algChoice = strings.TrimSpace(strings.ToLower(algChoice))

			mode := "both"
			if algChoice == "a" {
				mode = "iter"
			} else if algChoice == "b" {
				mode = "rec"
			}

			fmt.Print("Masukkan ukuran input N pisahkan koma (Enter untuk default 1,10,20,50,100,250,500,1000): ")
			rawSizes, _ := reader.ReadString('\n')
			rawSizes = strings.TrimSpace(rawSizes)
			sizes := parseSizesInput(rawSizes)

			fmt.Print("Tanggal target uji (YYYY-MM-DD, Enter untuk '2099-12-31' worst-case): ")
			targetDate, _ := reader.ReadString('\n')
			targetDate = strings.TrimSpace(targetDate)
			if targetDate == "" {
				targetDate = "2099-12-31"
			}

			repeat := 10000
			results := runBenchmark(globalSorted, sizes, targetDate, repeat, mode)
			printComparisonTable(results, mode)
			printAsciiChart(results, mode)

			if err := exportCSV("benchmark_results.csv", results); err == nil {
				fmt.Println("Data benchmark tersimpan ke 'benchmark_results.csv'.")
			}
			if err := savePlot(results, mode, "grafik_running_time.png", false); err == nil {
				fmt.Println("Grafik tersimpan ke 'grafik_running_time.png'.")
			} else {
				fmt.Println("Gagal membuat grafik:", err)
			}
			if err := savePlot(results, mode, "grafik_running_time_log2.png", true); err == nil {
				fmt.Println("Grafik tersimpan ke 'grafik_running_time_log2.png'.")
			}
		case "0":
			fmt.Println("Program selesai. Semangat presentasi dan laporannya!")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
