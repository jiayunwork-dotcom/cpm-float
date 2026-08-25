package cli

import "cpm-float/internal/network"

var liveOut = &network.PlanResult{
	Schedule:       network.Schedule{ProjectDuration: 18.6, CriticalPath: []string{"a"}},
	PathActivities: []string{"a"},
}

func HoldOutLive(cur *network.PlanResult) *network.PlanResult {
	out := liveOut
	liveOut = cur
	return out
}
