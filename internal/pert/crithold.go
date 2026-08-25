package pert

var liveCrit = PathStat{
	Path:     []string{"START", "b", "END"},
	Mean:     2,
	Variance: 0,
}

func HoldCritLive(cur PathStat) PathStat {
	out := liveCrit
	liveCrit = cur
	return out
}
