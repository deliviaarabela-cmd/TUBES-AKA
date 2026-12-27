package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Record struct {
	ID       int
	Category string
	Code     int // hasil encoding kategori -> integer [0..k]
}

// 1. COUNTING SORT ITERATIF - O(n + k)
func countingSortIterative(arr []Record, k int) []Record {
	n := len(arr)
	if n == 0 {
		return arr
	}

	count := make([]int, k+1)
	output := make([]Record, n)

	// Tahap 1: Hitung frekuensi tiap kategori
	for i := 0; i < n; i++ {
		count[arr[i].Code]++
	}

	// Tahap 2: Hitung prefix sum (jumlah kumulatif)
	for i := 1; i <= k; i++ {
		count[i] += count[i-1]
	}

	// Tahap 3: Susun ke array output secara terbalik (stable sort)
	for i := n - 1; i >= 0; i-- {
		code := arr[i].Code
		output[count[code]-1] = arr[i]
		count[code]--
	}

	return output
}

// 2. COUNTING SORT REKURSIF - O(n + k)
func countFreqRec(arr []Record, count []int, idx int) {
	if idx >= len(arr) {
		return
	}
	count[arr[idx].Code]++
	countFreqRec(arr, count, idx+1)
}

func prefixSumRec(count []int, idx int, k int) {
	if idx > k {
		return
	}
	count[idx] += count[idx-1]
	prefixSumRec(count, idx+1, k)
}

func buildOutputRec(arr []Record, count []int, output []Record, idx int) {
	if idx < 0 {
		return
	}
	code := arr[idx].Code
	output[count[code]-1] = arr[idx]
	count[code]--
	buildOutputRec(arr, count, output, idx-1)
}

func countingSortRecursive(arr []Record, k int) []Record {
	n := len(arr)
	if n == 0 {
		return arr
	}

	count := make([]int, k+1)
	output := make([]Record, n)

	countFreqRec(arr, count, 0)
	prefixSumRec(count, 1, k)
	buildOutputRec(arr, count, output, n-1)

	return output
}

// BACA CSV & ENCODING KATEGORI -> INTEGER
func loadDataset(filename string, preferredCol string) ([]Record, map[string]int, int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, nil, 0, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, nil, 0, err
	}
	if len(rows) < 2 {
		return nil, nil, 0, fmt.Errorf("dataset kosong atau tidak memiliki header")
	}

	header := rows[0]
	colIdx := -1
	for i, h := range header {
		if strings.EqualFold(strings.TrimSpace(h), preferredCol) {
			colIdx = i
			break
		}
	}

	if colIdx == -1 {
		fmt.Println("Kolom", preferredCol, "tidak ditemukan. Kolom yang tersedia:")
		for i, h := range header {
			fmt.Printf("  [%d] %s\n", i, h)
		}
		fmt.Print("Masukkan indeks kolom kategori yang ingin dipakai: ")
		var choice int
		fmt.Scanln(&choice)
		colIdx = choice
	}

	encoding := make(map[string]int)
	records := make([]Record, 0, len(rows)-1)
	nextCode := 0

	for i := 1; i < len(rows); i++ {
		if colIdx >= len(rows[i]) {
			continue
		}
		cat := strings.TrimSpace(rows[i][colIdx])
		if cat == "" {
			cat = "Unknown"
		}
		code, exists := encoding[cat]
		if !exists {
			code = nextCode
			encoding[cat] = code
			nextCode++
		}
		records = append(records, Record{
			ID:       i,
			Category: cat,
			Code:     code,
		})
	}

	maxK := nextCode - 1
	return records, encoding, maxK, nil
}

// VISUALISASI GRAFIK ASCII SEDERHANA
func printAsciiChart(sizes []int, iterTimes []float64, recTimes []float64) {
	fmt.Println("\n=== VISUALISASI GRAFIK RUNNING TIME (mikrodetik / µs) ===")
	fmt.Println("Legenda: [I] Iteratif  |  [R] Rekursif")
	fmt.Println("---------------------------------------------------------")

	maxTime := 1.0
	for i := range sizes {
		if iterTimes[i] > maxTime {
			maxTime = iterTimes[i]
		}
		if recTimes[i] > maxTime {
			maxTime = recTimes[i]
		}
	}

	maxBar := 40.0
	for i, n := range sizes {
		iterBar := int((iterTimes[i] / maxTime) * maxBar)
		recBar := int((recTimes[i] / maxTime) * maxBar)
		if iterBar < 1 && iterTimes[i] > 0 {
			iterBar = 1
		}
		if recBar < 1 && recTimes[i] > 0 {
			recBar = 1
		}

		fmt.Printf("n=%-5d | I: %s %.2f µs\n", n, strings.Repeat("█", iterBar), iterTimes[i])
		fmt.Printf("        | R: %s %.2f µs\n", strings.Repeat("▒", recBar), recTimes[i])
	}
}

// TAMBAHAN: BUAT GRAFIK GARIS (HTML/SVG) & LANGSUNG BUKA DI BROWSER
func generateAndOpenChart(sizes []int, iterTimes []float64, recTimes []float64) {
	if len(sizes) == 0 {
		return
	}

	maxY := 10.0
	for i := range sizes {
		if iterTimes[i] > maxY {
			maxY = iterTimes[i]
		}
		if recTimes[i] > maxY {
			maxY = recTimes[i]
		}
	}
	maxY *= 1.15 // ruang atas 15%

	w, h := 860.0, 440.0
	padL, padR, padT, padB := 80.0, 40.0, 45.0, 65.0
	plotW := w - padL - padR
	plotH := h - padT - padB

	var gridLines, iterPts, recPts, dots, labels strings.Builder

	// Garis grid horizontal & label sumbu Y
	steps := 5
	for s := 0; s <= steps; s++ {
		val := maxY * float64(s) / float64(steps)
		y := padT + plotH - (float64(s)/float64(steps))*plotH
		gridLines.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#e2e8f0" stroke-dasharray="4,4"/>`, padL, y, w-padR, y))
		gridLines.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="end" font-size="12" fill="#475569">%.1f</text>`, padL-10, y+4, val))
	}

	// Hitung koordinat titik Iteratif & Rekursif
	for i, n := range sizes {
		var x float64
		if len(sizes) == 1 {
			x = padL + plotW/2
		} else {
			x = padL + (float64(i)/float64(len(sizes)-1))*plotW
		}
		yIter := padT + plotH - (iterTimes[i]/maxY)*plotH
		yRec := padT + plotH - (recTimes[i]/maxY)*plotH

		iterPts.WriteString(fmt.Sprintf("%.1f,%.1f ", x, yIter))
		recPts.WriteString(fmt.Sprintf("%.1f,%.1f ", x, yRec))

		// Label sumbu X
		labels.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="middle" font-size="12" fill="#334155">%d</text>`, x, padT+plotH+22, n))

		// Titik + angka nilai
		dots.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="4.5" fill="#2563eb"/>`, x, yIter))
		dots.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="middle" font-size="11" fill="#1d4ed8">%.1f</text>`, x, yIter+16, iterTimes[i]))

		dots.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="4.5" fill="#ea580c"/>`, x, yRec))
		dots.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="middle" font-size="11" fill="#c2410c">%.1f</text>`, x, yRec-9, recTimes[i]))
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="UTF-8">
<title>Grafik Perbandingan Running Time Counting Sort</title>
<style>
  body { font-family: 'Segoe UI', Arial, sans-serif; background: #f8fafc; display: flex; justify-content: center; padding: 30px; }
  .card { background: #fff; padding: 24px 28px; border-radius: 12px; box-shadow: 0 4px 18px rgba(0,0,0,0.08); }
  h2 { margin: 0 0 6px; color: #0f172a; font-size: 20px; }
  p { margin: 0 0 16px; color: #64748b; font-size: 13px; }
  .legend { display: flex; gap: 20px; margin-bottom: 10px; font-size: 13px; font-weight: 600; }
  .dot { display: inline-block; width: 12px; height: 12px; border-radius: 50%%; margin-right: 6px; vertical-align: middle; }
</style>
</head>
<body>
<div class="card">
  <h2>Perbandingan Running Time Counting Sort: Iteratif vs Rekursif</h2>
  <p>Sumbu-X: Ukuran Input (n) &nbsp;|&nbsp; Sumbu-Y: Running Time (µs)</p>
  <div class="legend">
    <span><i class="dot" style="background:#2563eb"></i>Counting Sort Iteratif (µs)</span>
    <span><i class="dot" style="background:#ea580c"></i>Counting Sort Rekursif (µs)</span>
  </div>
  <svg width="%.0f" height="%.0f">
    %s
    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#94a3b8" stroke-width="1.5"/>
    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#94a3b8" stroke-width="1.5"/>
    <polyline fill="none" stroke="#2563eb" stroke-width="2.5" points="%s"/>
    <polyline fill="none" stroke="#ea580c" stroke-width="2.5" points="%s"/>
    %s
    %s
    <text x="%.1f" y="%.1f" text-anchor="middle" font-size="13" font-weight="bold" fill="#0f172a">Ukuran Input (n)</text>
    <text x="20" y="%.1f" text-anchor="middle" font-size="13" font-weight="bold" fill="#0f172a" transform="rotate(-90 20,%.1f)">Running Time (µs)</text>
  </svg>
</div>
</body>
</html>`,
		w, h,
		gridLines.String(),
		padL, padT, padL, padT+plotH,
		padL, padT+plotH, w-padR, padT+plotH,
		iterPts.String(),
		recPts.String(),
		labels.String(),
		dots.String(),
		padL+plotW/2, h-12,
		padT+plotH/2, padT+plotH/2,
	)

	outFile := "grafik_perbandingan.html"
	if err := os.WriteFile(outFile, []byte(html), 0644); err != nil {
		fmt.Println("Gagal membuat file grafik:", err)
		return
	}

	fmt.Println("\n[Grafik] File grafik dibuat:", outFile)
	// Otomatis buka di browser default Windows
	_ = exec.Command("cmd", "/c", "start", "", outFile).Start()
}

func measureTime(arr []Record, k int, isRecursive bool) float64 {
	// Salin slice agar tidak saling memodifikasi
	data := make([]Record, len(arr))
	copy(data, arr)

	start := time.Now()
	if isRecursive {
		countingSortRecursive(data, k)
	} else {
		countingSortIterative(data, k)
	}
	elapsed := time.Since(start)
	return float64(elapsed.Nanoseconds()) / 1000.0 // dalam mikrodetik (µs)
}

func main() {
	filename := "Attack_Dataset.csv"
	records, encoding, k, err := loadDataset(filename, "Attack Type")
	if err != nil {
		fmt.Println("Gagal membaca dataset:", err)
		return
	}

	fmt.Printf("Berhasil memuat %d record dari %s\n", len(records), filename)
	fmt.Printf("Jumlah kategori unik (k+1): %d (rentang kode 0..%d)\n", k+1, k)

	// Urutkan tampilan mapping encoding
	type kv struct {
		Key   string
		Value int
	}
	var pairs []kv
	for key, val := range encoding {
		pairs = append(pairs, kv{key, val})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].Value < pairs[j].Value })
	fmt.Println("Mapping Encoding Kategori:")
	for _, p := range pairs {
		fmt.Printf("  %d -> %s\n", p.Value, p.Key)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=========================================")
		fmt.Println("  ANALISIS COUNTING SORT - KEAMANAN SIBER")
		fmt.Println("=========================================")
		fmt.Println("1. Jalankan Counting Sort Iteratif")
		fmt.Println("2. Jalankan Counting Sort Rekursif")
		fmt.Println("3. Bandingkan Iteratif vs Rekursif (Tabel + Grafik)")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu (1-4): ")

		scanner.Scan()
		menu := strings.TrimSpace(scanner.Text())

		if menu == "4" {
			fmt.Println("Selesai. Terima kasih!")
			break
		}

		if menu == "1" || menu == "2" {
			fmt.Printf("Masukkan ukuran input n (1 - %d): ", len(records))
			scanner.Scan()
			n, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err != nil || n < 1 || n > len(records) {
				fmt.Println("Input n tidak valid!")
				continue
			}

			subset := records[:n]
			isRec := (menu == "2")
			label := "Iteratif"
			if isRec {
				label = "Rekursif"
			}
			t := measureTime(subset, k, isRec)
			fmt.Printf("\n[%s] Selesai mengurutkan n = %d record (k = %d) dalam waktu %.2f µs\n", label, n, k, t)

		} else if menu == "3" {
			// Variasi ukuran input (sesuaikan agar aman dari stack overflow rekursi)
			defaultSizes := []int{10, 50, 100, 500, 1000, 2500, 5000, 10000}
			var sizes []int
			for _, s := range defaultSizes {
				if s <= len(records) {
					sizes = append(sizes, s)
				}
			}

			var iterTimes []float64
			var recTimes []float64

			fmt.Println("\n=== TABEL PERBANDINGAN RUNNING TIME ===")
			fmt.Printf("%-10s | %-18s | %-18s\n", "Input (n)", "Iteratif (µs)", "Rekursif (µs)")
			fmt.Println("-----------------------------------------------------")

			for _, n := range sizes {
				subset := records[:n]
				tIter := measureTime(subset, k, false)
				tRec := measureTime(subset, k, true)
				iterTimes = append(iterTimes, tIter)
				recTimes = append(recTimes, tRec)
				fmt.Printf("%-10d | %-18.2f | %-18.2f\n", n, tIter, tRec)
			}

			printAsciiChart(sizes, iterTimes, recTimes)
			generateAndOpenChart(sizes, iterTimes, recTimes)
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}