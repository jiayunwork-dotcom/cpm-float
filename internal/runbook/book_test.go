package runbook

import (
	"errors"
	"testing"

	"cpm-float/internal/network"
)

func TestBookAddGetRemove(t *testing.T) {
	b := NewBook(4)
	e := Entry{
		ID: "run-1",
		Input: network.Input{Activities: []network.Activity{
			{ID: "a", Duration: 2},
		}},
		Duration:     2,
		CriticalPath: []string{"a"},
		Activities:   []ActivitySummary{{ID: "a", Critical: true}},
	}
	if err := b.Add(e); err != nil {
		t.Fatal(err)
	}
	if b.Len() != 1 || b.NextSeq() != 1 {
		t.Fatalf("len=%d seq=%d", b.Len(), b.NextSeq())
	}
	got, ok := b.Get("run-1")
	if !ok || got.Duration != 2 {
		t.Fatalf("get failed: %+v", got)
	}
	if err := b.Add(e); !errors.Is(err, ErrExists) {
		t.Fatalf("duplicate err=%v", err)
	}
	if !b.Remove("run-1") {
		t.Fatal("remove failed")
	}
}

func TestBookRenameFreezeSetNote(t *testing.T) {
	b := NewBook(8)
	if err := b.Add(Entry{
		ID: "a",
		Input: network.Input{Activities: []network.Activity{
			{ID: "x", Duration: 1},
		}},
		Duration: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := b.Rename("a", "b"); err != nil {
		t.Fatal(err)
	}
	if err := b.Freeze("b"); err != nil {
		t.Fatal(err)
	}
	if err := b.SetNote("b", "changed"); !errors.Is(err, ErrFrozen) {
		t.Fatalf("frozen set note err=%v", err)
	}
}

func TestValidateRejectsBadEntries(t *testing.T) {
	bad := []Entry{
		{ID: "", Input: network.Input{Activities: []network.Activity{{ID: "a", Duration: 1}}}},
		{ID: "x", Input: network.Input{}, Duration: 1},
		{ID: "x", Input: network.Input{Activities: []network.Activity{{ID: "a", Duration: 1}}}, Duration: -1},
	}
	for i, e := range bad {
		if err := e.Validate(); err == nil {
			t.Fatalf("entry %d should fail", i)
		}
	}
}

func TestDerivedStats(t *testing.T) {
	b := NewBook(16)
	for _, e := range []Entry{
		{ID: "a", Input: network.Input{Activities: []network.Activity{{ID: "a", Duration: 2}}}, Duration: 2, CriticalPath: []string{"a"}, Activities: []ActivitySummary{{ID: "a", Critical: true}}},
		{ID: "b", Input: network.Input{Activities: []network.Activity{{ID: "a", Duration: 4}}}, Duration: 4, CriticalPath: []string{"a"}, Activities: []ActivitySummary{{ID: "a", Critical: true}}},
		{ID: "c", Input: network.Input{Activities: []network.Activity{{ID: "a", Duration: 3}}}, Duration: 3},
	} {
		if err := b.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	avg, n := b.AverageDuration()
	if n != 3 || avg != 3 {
		t.Fatalf("avg=%v n=%d", avg, n)
	}
	longest, id := b.LongestProject()
	if id != "b" || longest != 4 {
		t.Fatalf("longest=%v id=%s", longest, id)
	}
	if b.CriticalActivityCount() != 2 {
		t.Fatalf("critical count=%d", b.CriticalActivityCount())
	}
	if b.HasCriticalPath() != 2 {
		t.Fatalf("has path=%d", b.HasCriticalPath())
	}
	sim := b.Similar(network.Input{Activities: []network.Activity{{ID: "a", Duration: 2}}}, 0.1)
	if len(sim) != 1 || sim[0].ID != "a" {
		t.Fatalf("similar=%+v", sim)
	}
}
