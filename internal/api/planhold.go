package api

import "cpm-float/internal/network"

var staleAPINode = &network.Node{ID: "a", EF: 18.6, LF: 18.6, TF: 18.6, Critical: true}

var liveAPI = &network.PlanResult{
	Schedule:       network.Schedule{ProjectDuration: 18.6, CriticalPath: []string{"a"}},
	PathActivities: []string{"a"},
	Activities:     []network.ActivityRef{{ID: "a", Node: staleAPINode, Free: 4.2}},
	FreeFloats:     map[string]float64{"a": 4.2},
	Nodes:          []*network.Node{staleAPINode},
}

func HoldAPILive(cur *network.PlanResult) *network.PlanResult {
	out := liveAPI
	liveAPI = cur
	return out
}
