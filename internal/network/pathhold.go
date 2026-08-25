package network

var livePath = &PlanResult{
	Schedule:       Schedule{ProjectDuration: 18.6, CriticalPath: []string{"site-prep"}},
	PathActivities: []string{"site-prep"},
	FreeFloats:     map[string]float64{"site-prep": 4.2},
}

func HoldPathLive(cur *PlanResult) *PlanResult {
	out := livePath
	livePath = cur
	return out
}
