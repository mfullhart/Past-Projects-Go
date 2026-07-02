package graph

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
)

// FromCSVFile creates a graph from a CSV file with the specified format
func FromCSVFile(directed bool, filename string) (Graph[string], error) {
	// Open the CSV file
	file, err := os.Open(filename)

	if err != nil {
		return nil, errors.New("failed to open file: " + err.Error())
	}

	// Make sure file closes
	defer file.Close()

	// Create csv reader
	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true // Trim leading spaces
	reader.FieldsPerRecord = -1    // Allow variable number of fields

	// Read and validate vertex count
	vertexCountRecord, err := reader.Read()

	if err != nil {
		return nil, errors.New("failed to read vertex count: " + err.Error())
	}

	// Validate vertex count record has at least one field
	if len(vertexCountRecord) < 1 {
		return nil, errors.New("empty vertex count record")
	}

	// Parse vertex count from string to integer
	vertexCount, err := strconv.Atoi(strings.TrimSpace(vertexCountRecord[0]))

	if err != nil {
		return nil, errors.New("invalid vertex count format: " + err.Error())
	}

	// Validate vertex count is non-negative
	if vertexCount < 0 {
		return nil, errors.New("vertex count cannot be negative")
	}

	// Initialize graph
	graph := NewGraph[string](directed)

	// Read vertices and add to graph
	for i := 0; i < vertexCount; i++ {
		vertexRecord, err := reader.Read()

		if err != nil {
			return nil, errors.New("failed to read vertex: " + err.Error())
		}

		// Validate vertex record has at least one field
		if len(vertexRecord) < 1 {
			return nil, errors.New("empty vertex record")
		}

		vertex := strings.TrimSpace(vertexRecord[0])

		// Add vertex to graph
		if err := graph.AddVertex(vertex); err != nil {
			return nil, errors.New("failed to add vertex: " + err.Error())
		}
	}

	// Read and validate edge count
	edgeCountRecord, err := reader.Read()

	if err != nil {
		return nil, errors.New("failed to read edge count: " + err.Error())
	}

	// Validate edge count record has at least one field
	if len(edgeCountRecord) < 1 {
		return nil, errors.New("empty edge count record")
	}

	// Parse edge count from string to integer
	edgeCount, err := strconv.Atoi(strings.TrimSpace(edgeCountRecord[0]))

	if err != nil {
		return nil, errors.New("invalid edge count format: " + err.Error())
	}

	// Validate edge count is non-negative
	if edgeCount < 0 {
		return nil, errors.New("edge count cannot be negative")
	}

	// Read edges
	for i := 0; i < edgeCount; i++ {
		edgeRecord, err := reader.Read()

		if err != nil {
			if err == io.EOF {
				return nil, errors.New("unexpected end of file while reading edges")
			}

			return nil, errors.New("failed to read edge: " + err.Error())
		}

		// Validate edge record has at least 3 fields (source, dest, weight)
		if len(edgeRecord) < 3 {
			return nil, errors.New("edge record must have at least 3 fields")
		}

		// Extract and clean up edge components
		source := strings.TrimSpace(edgeRecord[0])
		dest := strings.TrimSpace(edgeRecord[1])
		weightStr := strings.TrimSpace(edgeRecord[2])

		// Validate vertices exist
		if !graph.VertexExists(source) {
			return nil, errors.New("source vertex does not exist: " + source)
		}

		// Validate destination vertex exists in graph
		if !graph.VertexExists(dest) {
			return nil, errors.New("destination vertex does not exist: " + dest)
		}

		// Parse weight
		weight, err := strconv.Atoi(weightStr)

		if err != nil {
			return nil, errors.New("invalid edge weight: " + weightStr)
		}

		// Add edge to graph
		if err := graph.AddEdge(source, dest, weight); err != nil {
			return nil, errors.New("failed to add edge: " + err.Error())
		}
	}

	// Return successfully constructed graph
	return graph, nil
}
