// It is clear that identifying the causal relation between events is crucial for numerous decision-making applications.
//  We will be looking at detecting causality through spans of narrative text.There are various definitions of causality from
//   philosophy to cognitive linguistics. Here we base our notion of causality on theory of causal verbs using forced dynamics.
//   More specifically, we will be looking at causal relations between events. For example, in the following sentences, there
//   is a causal relationship:Harry [fell]_e1 and [skinned]_e2 his knee.

// - There is a ‘cause’ relation between e1 and e2.

// Karla [earned]_e1 more money and finally [bought]_e2 a house.

// - There is an ‘cause’ relation between e1 and e2.

// Problem: We have built a classifier that is predicting such causal links between each given pair of events.
// The problem is that the classifier works locally and does not take the global big-picture into account, and hence,
// sometimes can predict contradictory and inconsistent links.

// For example:

// E1 causes E2

// E2 causes E3

// E3 causes E1.

// The above, has a causal loop, which is incorrect. The solution we'd like you to implement:

// Given a list of such causal relations between events, remove the necessary edges that are needed for breaking any causal loops.

package main

import (
	"fmt"
)

// dfs
// vis
// else

// 0->1
// 1->2
// 2->[0]
//[]

// 0->1
// 1-> 2
// 2-> 3

// 0->1
// 1->2
// 2->0
// 2->3
// 3->4
// 4->2

func dfs(adj [][]int, node int, vis []int, dfsvis []int) (bool, int, int) {
	vis[node] = 1
	dfsvis[node] = 1
	for i := 0; i < len(adj[node]); i++ {
		if vis[adj[node][i]] == 0 {
			if flag, _, _ := dfs(adj, adj[node][i], vis, dfsvis); flag == true {
				return true, node, adj[node][i]
			}
		} else if dfsvis[adj[node][i]] == 1 {
			return true, node, adj[node][i]
		}
	}
	dfsvis[node] = 0
	return false, -1, -1
}

func main() {
	n := 5
	adj := make([][]int, n)
	adj[0] = append(adj[0], 1)
	adj[1] = append(adj[1], 2)
	adj[2] = append(adj[2], 0)
	adj[2] = append(adj[2], 3)
	adj[3] = append(adj[3], 4)
	adj[4] = append(adj[4], 2)

	// repeat until no cycle is found
	for {
		vis := make([]int, n)
		dfsvis := make([]int, n)
		found := false

		for s := 0; s < n; s++ {
			if vis[s] != 0 {
				continue
			}
			hasCycle, node1, node2 := dfs(adj, s, vis, dfsvis)
			if hasCycle {
				// remove edge node1 -> node2
				temp := []int{}
				for k := 0; k < len(adj[node1]); k++ {
					if adj[node1][k] != node2 {
						temp = append(temp, adj[node1][k])
					}
				}
				adj[node1] = temp
				found = true
				break // restart scanning from scratch
			}
		}

		if !found {
			break
		}
	}

	for i := 0; i < n; i++ {
		fmt.Println("node", i, "adjlist", adj[i])
	}
}
