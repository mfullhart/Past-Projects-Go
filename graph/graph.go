package graph

import (
	"errors"
)

// Graph is an interface for essential graph operations
// Supports both directed and undirected graphs, and allows operations on vertices and edges.
type Graph[T comparable] interface {
	IsDirected() bool                                  // Returns true if the graph is directed
	GetVertices() []T                                  // Returns a list of all vertices in the graph
	GetAdjacent(vertex T) []T                          // Returns a list of vertices adjacent to the given vertex
	GetEdge(source T, destination T) (*Edge[T], bool)  // Returns the edge between two vertices, if it exists
	GetEdges() []Edge[T]                               // Returns a list of all edges in the graph
	GetEdgeWeight(source T, destination T) (int, bool) // Returns weight of the edge between two vertices, if it exists
	EdgeExists(source T, destination T) bool           // Checks if an edge exists between two vertice
	VertexExists(vertex T) bool                        // Checks if a vertex exists in the graph
	AddVertex(vertex T) error                          // Adds a new vertex to the graph
	RemoveVertex(vertex T) error                       // Removes a vertex and all its associated edges from the graph
	AddEdge(source T, destination T, weight int) error // Adds a new edge between two vertices with a given weight
	RemoveEdge(source T, destination T) error          // Removes the edge between two vertices
}

// Edge is a simple struct for weighted edges in a Graph
type Edge[T comparable] struct {
	source T   // The source vertex of the edge
	dest   T   // The destination vertex of the edge
	weight int // The weight of the edge
}

// pathToEdges converts a path (slice of vertices) into a slice of edges
// It iterates through the path and retrieves the corresponding edges from the graph.
func pathToEdges[T comparable](graph Graph[T], path []T) []Edge[T] {
	edges := make([]Edge[T], 0)

	for i := 0; i < len(path)-1; i++ {
		source := path[i]
		destination := path[i+1] // Fixed: use next vertex in path
		if edge, exists := graph.GetEdge(source, destination); exists {
			edges = append(edges, *edge)
		}
	}

	return edges
}

// NewGraph creates a new struct that implements the graph interface
func NewGraph[T comparable](directed bool) Graph[T] {
	return &ConcreteGraph[T]{
		directed: directed,
		vertices: make(map[T]bool),      // A map to store all vertices in the graph
		edges:    make(map[T]map[T]int), // A nested map to store edges and their weight
	}
}

// ConcreteGraph is a concrete implementation of the Graph interface
type ConcreteGraph[T comparable] struct {
	directed bool            // Indicates whether the graph is directed
	vertices map[T]bool      // A map to store vertices (key: vertex, value: existence)
	edges    map[T]map[T]int // A nested map to store edges (key: source vertex, value: map of destination vertices
	// and weights)
}

// IsDirected returns true if graph is directed
func (graph *ConcreteGraph[T]) IsDirected() bool {
	return graph.directed
}

// GetVertices returns a slice of all vertices in the graph
func (graph *ConcreteGraph[T]) GetVertices() []T {
	vertices := make([]T, 0, len(graph.vertices))

	for vertex := range graph.vertices {
		vertices = append(vertices, vertex)
	}

	return vertices
}

// GetAdjacent returns a slice of vertices adjacent to the given vertex
// Retrieves the destinations of all edges originating from the given vertex.
func (graph *ConcreteGraph[T]) GetAdjacent(vertex T) []T {
	adjacent := make([]T, 0)

	for dest := range graph.edges[vertex] {
		adjacent = append(adjacent, dest)
	}

	return adjacent
}

// GetEdge returns the edge between source and destination, if it exists
// It checks the edges map for the presence of the edge and returns it if found.
func (graph *ConcreteGraph[T]) GetEdge(source T, destination T) (*Edge[T], bool) {
	if weight, exists := graph.edges[source][destination]; exists {
		return &Edge[T]{source: source, dest: destination, weight: weight}, true
	}

	return nil, false
}

// GetEdges returns a slice of all edges in the graph
// For undirected graphs, it ensures that each edge is only included once.
func (graph ConcreteGraph[T]) GetEdges() []Edge[T] {
	edges := make([]Edge[T], 0)
	visited := make(map[T]map[T]bool)

	for source, destinations := range graph.edges {
		for dest, weight := range destinations {
			if graph.directed {
				// For directed graphs, add every edge
				edges = append(edges, Edge[T]{source: source, dest: dest, weight: weight})
			} else {

				// For undirected graphs, ensure each edge is only added once
				if visited[dest] == nil || !visited[dest][source] {
					if visited[source] == nil {
						visited[source] = make(map[T]bool)
					}
					visited[source][dest] = true
					edges = append(edges, Edge[T]{source: source, dest: dest, weight: weight})
				}
			}
		}
	}
	return edges
}

// GetEdgeWeight returns the weight of the edge between source and destination, if it exists
// It checks the edges map for the presence of the edge and returns its weight if found.
func (graph *ConcreteGraph[T]) GetEdgeWeight(source T, destination T) (int, bool) {
	if weight, exists := graph.edges[source][destination]; exists {
		return weight, true
	}

	return 0, false
}

// EdgeExists checks if an edge exists between source and destination
func (graph *ConcreteGraph[T]) EdgeExists(source T, destination T) bool {
	_, exists := graph.edges[source][destination]
	return exists
}

// VertexExists checks if a vertex exists in the graph
func (graph *ConcreteGraph[T]) VertexExists(vertex T) bool {
	_, exists := graph.vertices[vertex]
	return exists
}

// AddVertex adds a new vertex to the graph
// It returns an error if the vertex already exists.
func (graph *ConcreteGraph[T]) AddVertex(vertex T) error {
	if graph.VertexExists(vertex) {
		return errors.New("vertex already exists")
	}

	graph.vertices[vertex] = true
	graph.edges[vertex] = make(map[T]int)
	return nil
}

// RemoveVertex removes a vertex and all its associated edges from the graph
// It returns an error if the vertex does not exist.
func (graph *ConcreteGraph[T]) RemoveVertex(vertex T) error {
	if !graph.VertexExists(vertex) {
		return errors.New("vertex does not exist")
	}

	delete(graph.vertices, vertex)
	delete(graph.edges, vertex)
	for source := range graph.edges {
		delete(graph.edges[source], vertex)
	}

	return nil
}

// AddEdge adds a new edge between source and destination with the given weight
// It returns an error if either vertex does not exist or if the edge is a self-loop.
func (graph *ConcreteGraph[T]) AddEdge(source T, destination T, weight int) error {
	if !graph.VertexExists(source) || !graph.VertexExists(destination) {
		return errors.New("one or both vertices do not exist")
	}

	if source == destination {
		return errors.New("self-loops are not allowed")
	}

	graph.edges[source][destination] = weight
	if !graph.directed {
		graph.edges[destination][source] = weight
	}

	return nil
}

// RemoveEdge removes the edge between source and destination
// It returns an error if the edge does not exist.
func (graph *ConcreteGraph[T]) RemoveEdge(source T, destination T) error {
	if !graph.EdgeExists(source, destination) {
		return errors.New("edge does not exist")
	}

	delete(graph.edges[source], destination)

	if !graph.directed {
		delete(graph.edges[destination], source)
	}
	return nil
}
