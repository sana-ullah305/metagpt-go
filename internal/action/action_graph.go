package action

// ActionGraph is a lightweight dependency graph for action nodes.
// It mirrors the Python ActionGraph's topological ordering behavior.
type ActionGraph struct {
	Nodes          map[string]*ActionNode
	Edges          map[string][]string
	ExecutionOrder []string
}

func NewActionGraph() *ActionGraph {
	return &ActionGraph{Nodes: map[string]*ActionNode{}, Edges: map[string][]string{}}
}

func (g *ActionGraph) AddNode(node *ActionNode) {
	if node == nil {
		return
	}
	g.Nodes[node.Key] = node
}

func (g *ActionGraph) AddEdge(from, to *ActionNode) {
	if from == nil || to == nil {
		return
	}
	g.Edges[from.Key] = append(g.Edges[from.Key], to.Key)
	from.AddNext(to)
	to.AddPrev(from)
}

// TopologicalSort performs a DFS-based ordering (same shape as the Python
// implementation) and stores the result in ExecutionOrder.
func (g *ActionGraph) TopologicalSort() []string {
	visited := map[string]bool{}
	stack := make([]string, 0, len(g.Nodes))

	var visit func(string)
	visit = func(k string) {
		if visited[k] {
			return
		}
		visited[k] = true
		for _, n := range g.Edges[k] {
			visit(n)
		}
		// prepend
		stack = append([]string{k}, stack...)
	}
	for k := range g.Nodes {
		visit(k)
	}
	g.ExecutionOrder = stack
	return stack
}
