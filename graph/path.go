package graph

import (
	"math"
)

// PathCost calculates the total cost of a path (sum of edge weights) between the given vertices.
// It returns the total cost and a boolean indicating whether the path is valid (no missing edges).
func PathCost[T comparable](graph Graph[T], path []T) (totalCost int, pathValid bool) {
	// Checks if path has at least 2 vertices
	if len(path) < 2 {
		return 0, false
	}

	// Verify all vertices exist first
	for _, vertex := range path {
		if !graph.VertexExists(vertex) {
			// If any vertex is missing, the path is invalid
			return 0, false
		}
	}

	totalCost = 0

	// Iterate through each vertex pair in the path
	for pathIndex := 0; pathIndex < len(path)-1; pathIndex++ {
		sourceVertex := path[pathIndex]
		destinationVertex := path[pathIndex+1]

		// Try primary direction first
		weight, exists := graph.GetEdgeWeight(sourceVertex, destinationVertex)

		// For undirected graphs, try reverse direction if needed
		if !exists && !graph.IsDirected() {
			weight, exists = graph.GetEdgeWeight(destinationVertex, sourceVertex)
		}

		// If edge doesn't exist in wither direction, path is invalid
		if !exists {
			return 0, false
		}

		// Add edge weight to total path cost
		totalCost += weight

	}

	// Adjust undirected graph total cost to prevent double counting
	if !graph.IsDirected() {
		totalCost -= 1
	}

	return totalCost, true
}

// ShortestPath implements Dijkstra's algorithm to find the shortest path between two vertices.
// It returns the shortest path as a slice of vertices and a boolean indicating success.
func ShortestPath[T comparable](graph Graph[T], start T, end T) ([]T, bool) {

	// Checks and validates both start and end vertices exist in the graph
	if !graph.VertexExists(start) || !graph.VertexExists(end) {
		return nil, false
	}

	// Initialize data structures for Dijkstra's algorithm
	dist := make(map[T]int)     // Tracks shortest known distance to each vertex
	parent := make(map[T]T)     // Tracks previous vertex in shortest path
	visited := make(map[T]bool) // Tracks which vertices have been processed

	// Set initial distances to infinity except for start vertex
	for _, vertex := range graph.GetVertices() {
		dist[vertex] = math.MaxInt32
	}

	// Distance from start to itself is 0
	dist[start] = 0

	// Initialize parent map with zero value for start vertex
	var zero T
	parent[start] = zero

	// Track the number of unvisited vertices that still remain
	unvisitedCount := len(graph.GetVertices())
	foundEnd := false

	// Main Dijkstra's algorithm loop
	for unvisitedCount > 0 && !foundEnd {
		// Find the unvisited vertex with smallest known distance
		current := minDistanceVertex(dist, visited)

		// If smallest distance is infinity, cannot reach remaining vertices
		if dist[current] == math.MaxInt32 {
			unvisitedCount = 0 // Exit condition
		} else {
			// Check if we've reached our destination
			if current == end {
				foundEnd = true
			} else {
				// Mark current vertex as visited
				visited[current] = true
				unvisitedCount--

				// Update distances to all adjacent vertices
				for _, neighbor := range graph.GetAdjacent(current) {
					// Only process unvisited neighbors
					if !visited[neighbor] {
						// Get edge weight between current and neighbor
						weight, exists := graph.GetEdgeWeight(current, neighbor)
						if exists {
							// Calculate potential new distance
							newDist := dist[current] + weight

							// If found shorter path, update distance and parent
							if newDist < dist[neighbor] {
								dist[neighbor] = newDist
								parent[neighbor] = current
							}
						}
					}
				}
			}
		}
	}

	// Reconstruct the path from end to start
	path := reconstructPath(parent, start, end)
	if len(path) == 0 {
		return nil, false
	}

	return path, true
}

// minDistanceVertex finds the unvisited vertex with the smallest distance.
func minDistanceVertex[T comparable](dist map[T]int, visited map[T]bool) T {
	minDistance := math.MaxInt32
	var minVertex T

	// Iterate through all vertices to find minimum unvisited distance
	for vertex, distance := range dist {
		// Only consider unvisited vertices
		if !visited[vertex] && distance < minDistance {
			minDistance = distance
			minVertex = vertex
		}
	}

	return minVertex
}

// reconstructPath builds the shortest path from the `parent` map.
func reconstructPath[T comparable](parent map[T]T, start T, end T) []T {
	// Handles case where start and end are the same
	if start == end {
		return []T{start}
	}

	path := make([]T, 0)
	current := end

	// Go backwards from end to start using parent pointers
	for current != start {
		path = append([]T{current}, path...)
		prev, exists := parent[current]
		if !exists {
			return nil // No path exists
		}
		current = prev
	}

	// Add the start vertex to the path
	path = append([]T{start}, path...)

	return path
}
