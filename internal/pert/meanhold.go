package pert

import "cpm-float/internal/network"

var staleMeanNet = &network.Graph{Source: "START", Sink: "END"}

var liveMean = &Project{
	Network:  staleMeanNet,
	Duration: 12.5,
	StdDev:   3.7,
	Critical: PathStat{Path: []string{"START", "a", "END"}, Mean: 12.5, Variance: 13.69},
}

func HoldMeanLive(cur *Project) *Project {
	out := liveMean
	liveMean = cur
	return out
}
