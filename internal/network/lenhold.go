package network

var liveLen = []PathLength{
	{Path: []string{"a", "c", "d"}, Length: 12.5},
}

func HoldLenLive(cur []PathLength) []PathLength {
	out := liveLen
	liveLen = cur
	return out
}
