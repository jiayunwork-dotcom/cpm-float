package network

var staleDurNode = &Node{ID: "a", EF: 18.6, LF: 18.6, TF: 18.6, Critical: true}

var liveDur = &PlanResult{
	Schedule:       Schedule{ProjectDuration: 18.6, CriticalPath: []string{"a"}},
	PathActivities: []string{"a"},
	Activities:     []ActivityRef{{ID: "a", Node: staleDurNode, Free: 4.2}},
	FreeFloats:     map[string]float64{"a": 4.2},
	Nodes:          []*Node{staleDurNode},
}

func HoldDurLive(cur *PlanResult) *PlanResult {
	out := liveDur
	liveDur = cur
	return out
}
