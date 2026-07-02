# Analysis 5: Dijkstra Analysis

Include your answer in this README and submit it by creating an issue with the title `limit`.

1. Suppose we have a directed, weighted graph given by the following list of edges:

    [ (A, B, 1), (A, D, 9), (B, C, 1), (D, B, -20) ]

    Give a step-by-step description of how Dijkstra's algorithm proceeds (and fails!) on this graph to find shortest 
    paths from A.

   1. Initialize: set distance to A as 0 and the rest as infinity
      1. (A, 0)
   2. Node A (Current dist = 0)
      1. (B, 1), (D, 9)
   3. Node B (Current dist = 1)
      1. (C, 2), (D, 9)
   4. Node C (Current dist = 2)
      1. (D, 9)
   5. Node D (Current dist = 9)
      1. (B, -11)
   6. Node B (Current dist = -11)
      1. (C, -10)
   7. Node C (Current dist = -10)
      1. No outgoing edges

Fails due to the negative weight edge (D, B, -20), because we should find a shorter path later on. Since we have to 
go back to nodes that were already processed to do that, it fails since we cannot go back.

---

2. Prove/justify why the longest path problem cannot be solved efficiently/greedily in general.

    - LPP has no known polynomial time algorithm to solve it efficiently. Since the Hamiltonian Path Problem is 
    NP-complete, finding the longest path has to be at least as difficult
    - Greedy methods don't guarantee the optimal solution for longest path and may need global optimization instead of
    local (do not consider future paths)