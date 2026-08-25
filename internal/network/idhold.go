package network

var liveIDs = []string{"START", "b", "END"}

func HoldNetIDs(cur []string) []string {
	out := liveIDs
	liveIDs = cur
	return out
}
