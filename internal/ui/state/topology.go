package state

import (
	"syncmaid/internal/taskconfig"
)

// TopologyRow represents one Source -> Destination edge across saved tasks.
type TopologyRow struct {
	TaskID      taskconfig.ID
	TaskName    string
	TaskKind    taskconfig.TaskKind
	SourcePath  string
	DestID      taskconfig.ID
	DestName    string
	TargetPath  string
	Strategy    taskconfig.Strategy
	CascadeRole string // "", "upstream", "downstream", "both"
	OverlapWarn bool
}

// CascadeChain captures a detected Task A Target -> Task B Source dependency.
type CascadeChain struct {
	UpstreamID     taskconfig.ID
	UpstreamName   string
	SharedPath     string
	DownstreamID   taskconfig.ID
	DownstreamName string
	DownstreamDest string
}

// TopologyGraph summarizes cross-task routing relationships.
type TopologyGraph struct {
	Rows     []TopologyRow
	Cascades []CascadeChain
}

// BuildTopology computes all cross-task edges and highlights Target -> Source cascades.
func BuildTopology(tasks []taskconfig.Task) TopologyGraph {
	var g TopologyGraph
	upstreamByRow := map[int]bool{}
	downstreamByRow := map[int]bool{}

	for _, t := range tasks {
		for _, d := range t.Destinations {
			g.Rows = append(g.Rows, TopologyRow{
				TaskID:     t.ID,
				TaskName:   t.Name,
				TaskKind:   t.Kind,
				SourcePath: t.SourcePath,
				DestID:     d.ID,
				DestName:   d.Name,
				TargetPath: d.Target.Path,
				Strategy:   d.Strategy,
			})
		}
	}

	for i := range g.Rows {
		for j := range g.Rows {
			if i == j || g.Rows[i].TaskID == g.Rows[j].TaskID {
				continue
			}
			// Cascade: Row i Target overlaps Row j Source
			if g.Rows[i].TargetPath != "" && g.Rows[j].SourcePath != "" &&
				taskconfig.PathsOverlap(g.Rows[i].TargetPath, g.Rows[j].SourcePath) {
				upstreamByRow[i] = true
				downstreamByRow[j] = true
				g.Cascades = append(g.Cascades, CascadeChain{
					UpstreamID:     g.Rows[i].TaskID,
					UpstreamName:   g.Rows[i].TaskName,
					SharedPath:     g.Rows[i].TargetPath,
					DownstreamID:   g.Rows[j].TaskID,
					DownstreamName: g.Rows[j].TaskName,
					DownstreamDest: g.Rows[j].TargetPath,
				})
			}
			// Illegal overlap: two different tasks share overlapping sources or overlapping targets
			if taskconfig.PathsOverlap(g.Rows[i].SourcePath, g.Rows[j].SourcePath) ||
				taskconfig.PathsOverlap(g.Rows[i].TargetPath, g.Rows[j].TargetPath) {
				g.Rows[i].OverlapWarn = true
				g.Rows[j].OverlapWarn = true
			}
		}
	}

	for i := range g.Rows {
		up := upstreamByRow[i]
		down := downstreamByRow[i]
		switch {
		case up && down:
			g.Rows[i].CascadeRole = "both"
		case up:
			g.Rows[i].CascadeRole = "upstream"
		case down:
			g.Rows[i].CascadeRole = "downstream"
		}
	}
	return g
}

// TopologyNode represents one task card inside a layered relationship graph.
type TopologyNode struct {
	TaskID      taskconfig.ID
	TaskName    string
	TaskKind    taskconfig.TaskKind
	SourcePath  string
	DestCount   int
	Layer       int
	CascadeRole string // "", "upstream", "downstream", "both"
	OverlapWarn bool
}

// TopologyEdge represents a directed cascade link from an upstream task to a downstream task.
type TopologyEdge struct {
	FromID     taskconfig.ID
	ToID       taskconfig.ID
	SharedPath string
}

// BuildTopologyLayers arranges tasks into deterministic topological columns for visual rendering.
func BuildTopologyLayers(tasks []taskconfig.Task) ([][]TopologyNode, []TopologyEdge) {
	if len(tasks) == 0 {
		return nil, nil
	}

	g := BuildTopology(tasks)
	roleByTask := map[taskconfig.ID]string{}
	overlapByTask := map[taskconfig.ID]bool{}
	for _, r := range g.Rows {
		if r.OverlapWarn {
			overlapByTask[r.TaskID] = true
		}
		prev := roleByTask[r.TaskID]
		switch {
		case prev == "" || prev == r.CascadeRole:
			if r.CascadeRole != "" {
				roleByTask[r.TaskID] = r.CascadeRole
			}
		default:
			roleByTask[r.TaskID] = "both"
		}
	}

	edgeSeen := map[string]bool{}
	var edges []TopologyEdge
	inDegree := map[taskconfig.ID]int{}
	adj := map[taskconfig.ID][]taskconfig.ID{}
	for _, ch := range g.Cascades {
		key := string(ch.UpstreamID) + "->" + string(ch.DownstreamID)
		if edgeSeen[key] {
			continue
		}
		edgeSeen[key] = true
		edges = append(edges, TopologyEdge{
			FromID:     ch.UpstreamID,
			ToID:       ch.DownstreamID,
			SharedPath: ch.SharedPath,
		})
		adj[ch.UpstreamID] = append(adj[ch.UpstreamID], ch.DownstreamID)
		inDegree[ch.DownstreamID]++
	}

	layerOf := map[taskconfig.ID]int{}
	var queue []taskconfig.ID
	for _, t := range tasks {
		if inDegree[t.ID] == 0 {
			queue = append(queue, t.ID)
		}
	}
	visited := 0
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		visited++
		for _, nxt := range adj[cur] {
			if layerOf[nxt] < layerOf[cur]+1 {
				layerOf[nxt] = layerOf[cur] + 1
			}
			inDegree[nxt]--
			if inDegree[nxt] == 0 {
				queue = append(queue, nxt)
			}
		}
	}
	// Cycle-safe fallback: any remaining tasks stay in layer 0
	maxLayer := 0
	for _, t := range tasks {
		if l := layerOf[t.ID]; l > maxLayer {
			maxLayer = l
		}
	}

	layers := make([][]TopologyNode, maxLayer+1)
	for _, t := range tasks {
		l := layerOf[t.ID]
		layers[l] = append(layers[l], TopologyNode{
			TaskID:      t.ID,
			TaskName:    t.Name,
			TaskKind:    t.Kind,
			SourcePath:  t.SourcePath,
			DestCount:   len(t.Destinations),
			Layer:       l,
			CascadeRole: roleByTask[t.ID],
			OverlapWarn: overlapByTask[t.ID],
		})
	}
	return layers, edges
}
