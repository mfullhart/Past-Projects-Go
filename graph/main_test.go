package graph

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

// Helper functions remain the same
func pathCost[T comparable](edges []Edge[T]) int {
	sum := 0
	for _, e := range edges {
		sum += e.weight
	}
	return sum
}

func edgesToVertices[T comparable](edges []Edge[T]) []T {
	if len(edges) == 0 {
		return nil
	}
	path := make([]T, 0, len(edges)+1)
	path = append(path, edges[0].source)
	for _, e := range edges {
		path = append(path, e.dest)
	}
	return path
}

func isValidTour[T comparable](g Graph[T], path []T) bool {
	vertices := g.GetVertices()

	if len(path) != len(vertices)+1 {
		return false
	}
	if path[0] != path[len(path)-1] {
		return false
	}

	visited := make(map[T]bool)
	for i := 0; i < len(path)-1; i++ {
		if i > 0 && visited[path[i]] {
			return false
		}
		visited[path[i]] = true
	}

	if len(visited) != len(vertices) {
		return false
	}

	for i := 0; i < len(path)-1; i++ {
		if !g.EdgeExists(path[i], path[i+1]) {
			return false
		}
	}
	return true
}

func testTSPGraph(t *testing.T, n int, expectedCost int) {
	filename := filepath.Join("graphs", "data", fmt.Sprintf("graph_%d.csv", n))
	graph, err := FromCSVFile(false, filename)
	if err != nil {
		t.Fatalf("Failed to load graph: %v", err)
	}

	start := time.Now()
	tourEdges := BranchAndBoundTSPWithDefaultHeuristic(graph)
	elapsed := time.Since(start)

	cost := pathCost(tourEdges)
	if expectedCost != 0 && cost != expectedCost {
		t.Errorf("Expected cost %d, got %d", expectedCost, cost)
	}

	tourVertices := edgesToVertices(tourEdges)
	if !isValidTour(graph, tourVertices) {
		t.Errorf("Invalid tour for %d-vertex graph", n)
	}

	t.Logf("%2d-vertex graph: cost %4d (expected %4d) in %v",
		n, cost, expectedCost, elapsed.Round(time.Millisecond))
}

// Individual test functions for each graph size
func Test3VertexGraph(t *testing.T)  { testTSPGraph(t, 3, 115) }
func Test4VertexGraph(t *testing.T)  { testTSPGraph(t, 4, 188) }
func Test5VertexGraph(t *testing.T)  { testTSPGraph(t, 5, 241) }
func Test6VertexGraph(t *testing.T)  { testTSPGraph(t, 6, 209) }
func Test7VertexGraph(t *testing.T)  { testTSPGraph(t, 7, 367) }
func Test8VertexGraph(t *testing.T)  { testTSPGraph(t, 8, 0) }
func Test9VertexGraph(t *testing.T)  { testTSPGraph(t, 9, 0) }
func Test10VertexGraph(t *testing.T) { testTSPGraph(t, 10, 0) }
func Test11VertexGraph(t *testing.T) { testTSPGraph(t, 11, 0) }
func Test12VertexGraph(t *testing.T) { testTSPGraph(t, 12, 0) }
func Test13VertexGraph(t *testing.T) { testTSPGraph(t, 13, 0) }
func Test14VertexGraph(t *testing.T) { testTSPGraph(t, 14, 0) }
func Test15VertexGraph(t *testing.T) { testTSPGraph(t, 15, 0) }
func Test16VertexGraph(t *testing.T) { testTSPGraph(t, 16, 0) }
func Test17VertexGraph(t *testing.T) { testTSPGraph(t, 17, 0) }
func Test18VertexGraph(t *testing.T) { testTSPGraph(t, 18, 0) }
func Test19VertexGraph(t *testing.T) { testTSPGraph(t, 19, 0) }
func Test20VertexGraph(t *testing.T) { testTSPGraph(t, 20, 0) }
func Test21VertexGraph(t *testing.T) { testTSPGraph(t, 21, 0) }
func Test22VertexGraph(t *testing.T) { testTSPGraph(t, 22, 0) }
func Test23VertexGraph(t *testing.T) { testTSPGraph(t, 23, 0) }
func Test24VertexGraph(t *testing.T) { testTSPGraph(t, 24, 0) }
func Test25VertexGraph(t *testing.T) { testTSPGraph(t, 25, 0) }
func Test26VertexGraph(t *testing.T) { testTSPGraph(t, 26, 0) }
func Test27VertexGraph(t *testing.T) { testTSPGraph(t, 27, 0) }
func Test28VertexGraph(t *testing.T) { testTSPGraph(t, 28, 0) }
func Test29VertexGraph(t *testing.T) { testTSPGraph(t, 29, 0) }
func Test30VertexGraph(t *testing.T) { testTSPGraph(t, 30, 0) }
func Test31VertexGraph(t *testing.T) { testTSPGraph(t, 31, 0) }
func Test32VertexGraph(t *testing.T) { testTSPGraph(t, 32, 0) }
func Test33VertexGraph(t *testing.T) { testTSPGraph(t, 33, 0) }
func Test34VertexGraph(t *testing.T) { testTSPGraph(t, 34, 0) }
func Test35VertexGraph(t *testing.T) { testTSPGraph(t, 35, 0) }
func Test36VertexGraph(t *testing.T) { testTSPGraph(t, 36, 0) }
func Test37VertexGraph(t *testing.T) { testTSPGraph(t, 37, 0) }
func Test38VertexGraph(t *testing.T) { testTSPGraph(t, 38, 0) }
func Test39VertexGraph(t *testing.T) { testTSPGraph(t, 39, 0) }
func Test40VertexGraph(t *testing.T) { testTSPGraph(t, 40, 0) }

// Benchmark functions for each graph size
func benchmarkTSPGraph(b *testing.B, n int) {
	filename := filepath.Join("graphs", "data", fmt.Sprintf("graph_%d.csv", n))
	graph, err := FromCSVFile(false, filename)
	if err != nil {
		b.Fatalf("Failed to load graph: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = BranchAndBoundTSPWithDefaultHeuristic(graph)
	}
}

func Benchmark3VertexGraph(b *testing.B)  { benchmarkTSPGraph(b, 3) }
func Benchmark4VertexGraph(b *testing.B)  { benchmarkTSPGraph(b, 4) }
func Benchmark5VertexGraph(b *testing.B)  { benchmarkTSPGraph(b, 5) }
func Benchmark6VertexGraph(b *testing.B)  { benchmarkTSPGraph(b, 6) }
func Benchmark7VertexGraph(b *testing.B)  { benchmarkTSPGraph(b, 7) }
func Benchmark8VertexGraph(b *testing.B)  { benchmarkTSPGraph(b, 8) }
func Benchmark9VertexGraph(b *testing.B)  { benchmarkTSPGraph(b, 9) }
func Benchmark10VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 10) }
func Benchmark11VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 11) }
func Benchmark12VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 12) }
func Benchmark13VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 13) }
func Benchmark14VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 14) }
func Benchmark15VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 15) }
func Benchmark16VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 16) }
func Benchmark17VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 17) }
func Benchmark18VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 18) }
func Benchmark19VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 19) }
func Benchmark20VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 20) }
func Benchmark21VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 21) }
func Benchmark22VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 22) }
func Benchmark23VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 23) }
func Benchmark24VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 24) }
func Benchmark25VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 25) }
func Benchmark26VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 26) }
func Benchmark27VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 27) }
func Benchmark28VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 28) }
func Benchmark29VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 29) }
func Benchmark30VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 30) }
func Benchmark31VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 31) }
func Benchmark32VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 32) }
func Benchmark33VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 33) }
func Benchmark34VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 34) }
func Benchmark35VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 35) }
func Benchmark36VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 36) }
func Benchmark37VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 37) }
func Benchmark38VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 38) }
func Benchmark39VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 39) }
func Benchmark40VertexGraph(b *testing.B) { benchmarkTSPGraph(b, 40) }
