package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// Representasi Graf menggunakan Adjacency List
// Setiap key adalah Place_ID (Vertex), value adalah daftar Place_ID yang terhubung (Edge)
type Graph struct {
	Vertices int
	Adj      [][]int
}

// Struktur hasil benchmark per ukuran input (V dan E)
type BenchmarkResult struct {
	Vertices        int   `json:"vertices"`
	Edges           int   `json:"edges"`
	VPlusE          int   `json:"v_plus_e"`
	IterativeNs     int64 `json:"iterative_ns"`
	RecursiveNs     int64 `json:"recursive_ns"`
	ComponentsIter  int   `json:"components_iter"`
	ComponentsRec   int   `json:"components_rec"`
}

// Membangun graf simulasi dari struktur package_tourism (setiap paket berisi 5 destinasi yang saling terhubung)
func buildTourismGraph(numVertices int, numPackages int) Graph {
	g := Graph{
		Vertices: numVertices,
		Adj:      make([][]int, numVertices),
	}

	r := rand.New(rand.NewSource(42)) // seed tetap agar hasil konsisten

	for p := 0; p < numPackages; p++ {
		// Pilih 5 destinasi acak dalam 1 paket wisata (seperti Place_Tourism1..5)
		places := make([]int, 5)
		for i := 0; i < 5; i++ {
			places[i] = r.Intn(numVertices)
		}
		// Hubungkan berurutan membentuk rute: 1-2, 2-3, 3-4, 4-5 (Undirected Edge)
		for i := 0; i < 4; i++ {
			u := places[i]
			v := places[i+1]
			if u != v {
				g.Adj[u] = append(g.Adj[u], v)
				g.Adj[v] = append(g.Adj[v], u)
			}
		}
	}
	return g
}

// Hitung jumlah total edge unik (untuk pelaporan E di tabel & grafik)
func countEdges(g Graph) int {
	totalDegree := 0
	for i := 0; i < g.Vertices; i++ {
		totalDegree += len(g.Adj[i])
	}
	return totalDegree / 2
}

// 1. DFS ITERATIF menggunakan Stack (O(V + E) waktu, aman dari Stack Overflow)
func countConnectedComponentsIterative(g Graph) int {
	visited := make([]bool, g.Vertices)
	stack := make([]int, 0, g.Vertices)
	components := 0

	for i := 0; i < g.Vertices; i++ {
		if !visited[i] {
			components++
			visited[i] = true
			stack = append(stack, i)

			for len(stack) > 0 {
				// Pop dari stack
				top := len(stack) - 1
				curr := stack[top]
				stack = stack[:top]

				for _, neighbor := range g.Adj[curr] {
					if !visited[neighbor] {
						visited[neighbor] = true
						stack = append(stack, neighbor)
					}
				}
			}
		}
	}
	return components
}

// 2. DFS REKURSIF (O(V + E) waktu, menggunakan Call Stack sistem)
func dfsRecursive(g Graph, node int, visited []bool) {
	visited[node] = true
	for _, neighbor := range g.Adj[node] {
		if !visited[neighbor] {
			dfsRecursive(g, neighbor, visited)
		}
	}
}

func countConnectedComponentsRecursive(g Graph) int {
	visited := make([]bool, g.Vertices)
	components := 0

	for i := 0; i < g.Vertices; i++ {
		if !visited[i] {
			components++
			dfsRecursive(g, i, visited)
		}
	}
	return components
}

func benchmarkHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Skala pengujian jumlah Vertex (Destinasi Wisata)
	// Paket dibuat proporsional agar graf memiliki kombinasi connected component yang menarik
	testSizes := []int{10, 50, 100, 250, 500, 1000, 2000, 3500, 5000}
	var results []BenchmarkResult

	for _, v := range testSizes {
		numPackages := v / 3 // rata-rata edge proporsional terhadap V
		if numPackages < 2 {
			numPackages = 2
		}
		g := buildTourismGraph(v, numPackages)
		edges := countEdges(g)

		// Ukur DFS Iteratif (rata-rata 50 kali eksekusi)
		var totalIterTime int64 = 0
		compIter := 0
		for k := 0; k < 50; k++ {
			start := time.Now()
			compIter = countConnectedComponentsIterative(g)
			totalIterTime += time.Since(start).Nanoseconds()
		}

		// Ukur DFS Rekursif (rata-rata 50 kali eksekusi)
		var totalRecTime int64 = 0
		compRec := 0
		for k := 0; k < 50; k++ {
			start := time.Now()
			compRec = countConnectedComponentsRecursive(g)
			totalRecTime += time.Since(start).Nanoseconds()
		}

		results = append(results, BenchmarkResult{
			Vertices:       v,
			Edges:          edges,
			VPlusE:         v + edges,
			IterativeNs:    totalIterTime / 50,
			RecursiveNs:    totalRecTime / 50,
			ComponentsIter: compIter,
			ComponentsRec:  compRec,
		})
	}

	json.NewEncoder(w).Encode(results)
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	http.HandleFunc("/api/benchmark", benchmarkHandler)

	fmt.Println("Server DFS Wisata berjalan di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}