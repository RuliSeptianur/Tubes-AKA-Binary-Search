# Binary Search: Iterative vs Recursive

## Deskripsi Proyek

Proyek ini merupakan implementasi dan analisis perbandingan algoritma Binary Search menggunakan bahasa pemrograman Go (Golang).

Penelitian ini membandingkan dua pendekatan Binary Search, yaitu Iteratif dan Rekursif, berdasarkan kompleksitas waktu, kompleksitas ruang, jumlah langkah pencarian, dan hasil pengukuran running time.

## Tujuan

- Mengimplementasikan algoritma Binary Search Iteratif dan Rekursif.
- Membandingkan jumlah langkah pencarian kedua algoritma.
- Menganalisis kompleksitas waktu dan ruang.
- Melakukan pengujian performa menggunakan benchmark.
- Memvisualisasikan hasil pengujian melalui grafik.

## Teknologi

- Go (Golang)
- CSV Dataset
- Benchmark Testing
- Data Visualization

## Struktur Repository

```text
TubesAKA
├── household_energy_consumption
├── results/
│   ├── benchmark_results.csv
│   ├── running_time.png
│   └── running_time_log.png
├── TubesAKA.go
├── go.mod
├── go.sum
└── README.md

```

## Cara Menjalankan Program

Pastikan Go sudah terinstal pada perangkat.

1. Clone repository:

```bash
git clone https://github.com/RuliSeptianur/Tubes-AKA-Binary Search.git
```

2. Masuk ke folder proyek:

```bash
cd TubesAKA
```

3. Jalankan program:

```bash
go run TubesAKA.go
```

## Hasil Pengujian

Pengujian dilakukan menggunakan beberapa variasi ukuran input, yaitu 1, 10, 20, 50, 100, 250, 500, dan 1000.

Hasil benchmark disimpan dalam format CSV dan divisualisasikan menggunakan grafik perbandingan running time.

Hasil pengujian menunjukkan bahwa kedua algoritma memiliki kompleksitas waktu O(log n), tetapi memiliki perbedaan mekanisme eksekusi dan kompleksitas ruang.

## Kompleksitas Algoritma

| Algoritma | Time Complexity | Space Complexity |
|---|---|---|
| Iteratif | O(log n) | O(1) |
| Rekursif | O(log n) | O(log n) |

## Dataset

Dataset yang digunakan adalah Household Energy Consumption yang diperoleh dari Kaggle.

## Author

Kelompok 19:
- Ruli Septianur
- Syifa Rahim

Mata Kuliah: Analisis Kompleksitas Algoritma

Tahun: 2026
