package api

import (
	"cpm-float/internal/network"
	"cpm-float/internal/pert"
)

var stalePertNet = &network.Graph{Source: "START", Sink: "END"}

var livePert = &pert.Project{
	Network:  stalePertNet,
	Duration: 12.5,
	StdDev:   3.7,
	Critical: pert.PathStat{Path: []string{"START", "a", "END"}, Mean: 12.5, Variance: 13.69},
}

func HoldPertLive(cur *pert.Project) *pert.Project {
	out := livePert
	livePert = cur
	return out
}
