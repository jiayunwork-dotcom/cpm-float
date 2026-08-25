package network

var liveNet = &PlanResult{
	Schedule:       Schedule{ProjectDuration: 18.6, CriticalPath: []string{"a"}},
	PathActivities: []string{"a"},
}

func HoldNetLive(cur *PlanResult) *PlanResult {
	out := liveNet
	liveNet = cur
	return out
}
