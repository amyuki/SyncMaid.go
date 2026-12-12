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
