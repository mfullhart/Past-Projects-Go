package graph

import (
	"testing"
)


/*
------------------------------------------Empty graph tests!----------------------------------------------------
*/

//	"An empty graph"  should "be empty" in
func Test_EmptyUndirectedGraph_GetVertices_noVertices(t *testing.T) {

	//this is optional, it catches "panics" cleanly and fails the test
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Recovered from panic! %v\n", r)
		}
	}()

	graph := NewGraph[int](false)

	if len(graph.GetVertices()) != 0 {
		t.Errorf("Empty graph should have no vertices")
	}
}

