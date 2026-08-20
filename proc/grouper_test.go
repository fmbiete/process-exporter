package proc

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

type grouptest struct {
	grouper *Grouper
	procs   Iter
	want    GroupByName
}

//func (gt grouptest) run(c *C) {
//	_, err := gt.grouper.Update(gt.procs)
//	c.Assert(err, IsNil)
//
//	got := gt.grouper.curgroups()
//	c.Check(got, DeepEquals, gt.want, Commentf("diff %s", pretty.Compare(got, gt.want)))
//}

func rungroup(t *testing.T, gr *Grouper, procs Iter) GroupByName {
	_, groups, err := gr.Update(procs)
	if err != nil {
		t.Fatalf("group.Update error: %v", err)
	}

	return groups
}

// TestGrouperBasic tests core Update/curgroups functionality on single-proc
// groups: the grouper adds to counts and updates the other tracked metrics like
// Memory.
func TestGrouperBasic(t *testing.T) {
	p1, p2 := 1, 2
	n1, n2 := "g1", "g2"
	starttime := time.Unix(0, 0).UTC()

	tests := []struct {
		procs []IDInfo
		want  GroupByName
	}{
		{
			[]IDInfo{
				piinfost(p1, n1, Counts{1, 2, 3, 4, 5, 6, 0, 0}, Memory{ResidentBytes: 7, VirtualBytes: 8, VmSwapBytes: 0},
					Filedesc{4, 400}, 2, States{Other: 1}),
				piinfost(p2, n2, Counts{2, 3, 4, 5, 6, 7, 0, 0}, Memory{ResidentBytes: 8, VirtualBytes: 9, VmSwapBytes: 0},
					Filedesc{40, 400}, 3, States{Waiting: 1}),
			},
			GroupByName{
				"g1": Group{Counts: Counts{}, States: States{Other: 1}, Wchans: msi{}, Procs: 1, Memory: Memory{ResidentBytes: 7, VirtualBytes: 8}, OldestStartTime: starttime,
					OpenFDs: 4, WorstFDratio: 0.01, NumThreads: 2},
				"g2": Group{Counts: Counts{}, States: States{Waiting: 1}, Wchans: msi{}, Procs: 1, Memory: Memory{ResidentBytes: 8, VirtualBytes: 9}, OldestStartTime: starttime,
					OpenFDs: 40, WorstFDratio: 0.1, NumThreads: 3},
			},
		},
		{
			[]IDInfo{
				piinfost(p1, n1, Counts{2, 3, 4, 5, 6, 7, 0, 0},
					Memory{ResidentBytes: 6, VirtualBytes: 7, VmSwapBytes: 0}, Filedesc{100, 400}, 4, States{Zombie: 1}),
				piinfost(p2, n2, Counts{4, 5, 6, 7, 8, 9, 0, 0},
					Memory{ResidentBytes: 9, VirtualBytes: 8, VmSwapBytes: 0}, Filedesc{400, 400}, 2, States{Running: 1}),
			},
			GroupByName{
				"g1": Group{Counts: Counts{1, 1, 1, 1, 1, 1, 0, 0}, States: States{Zombie: 1}, Wchans: msi{}, Procs: 1,
					Memory: Memory{ResidentBytes: 6, VirtualBytes: 7}, OldestStartTime: starttime, OpenFDs: 100, WorstFDratio: 0.25, NumThreads: 4},
				"g2": Group{Counts: Counts{2, 2, 2, 2, 2, 2, 0, 0}, States: States{Running: 1}, Wchans: msi{}, Procs: 1,
					Memory: Memory{ResidentBytes: 9, VirtualBytes: 8}, OldestStartTime: starttime, OpenFDs: 400, WorstFDratio: 1, NumThreads: 2},
			},
		},
	}

	gr := NewGrouper(newNamer(n1, n2), false, false, false, 0, false, false)
	for i, tc := range tests {
		got := rungroup(t, gr, procInfoIter(tc.procs...))
		if diff := cmp.Diff(got, tc.want); diff != "" {
			t.Errorf("%d: curgroups differs: (-got +want)\n%s", i, diff)
		}
	}
}

// TestGrouperProcJoin tests the appearance of a new process in a group,
// and that all procs metrics contribute to a group.
func TestGrouperProcJoin(t *testing.T) {
	p1, p2 := 1, 2
	n1, n2 := "g1", "g1"
	starttime := time.Unix(0, 0).UTC()

	tests := []struct {
		procs []IDInfo
		want  GroupByName
	}{
		{
			[]IDInfo{
				piinfo(p1, n1, Counts{1, 2, 3, 4, 5, 6, 0, 0}, Memory{ResidentBytes: 3, VirtualBytes: 4, VmSwapBytes: 0}, Filedesc{4, 400}, 2),
			},
			GroupByName{
				"g1": Group{Counts: Counts{}, States: States{}, Wchans: msi{}, Procs: 1, Memory: Memory{ResidentBytes: 3, VirtualBytes: 4}, OldestStartTime: starttime, OpenFDs: 4, WorstFDratio: 0.01, NumThreads: 2},
			},
		}, {
			// The counts for pid2 won't be factored into the total yet because we only add
			// to counts starting with the second time we see a proc. Memory and FDs are
			// affected though.
			[]IDInfo{
				piinfost(p1, n1, Counts{3, 4, 5, 6, 7, 8, 0, 0},
					Memory{ResidentBytes: 3, VirtualBytes: 4, VmSwapBytes: 0}, Filedesc{4, 400}, 2, States{Running: 1}),
				piinfost(p2, n2, Counts{1, 1, 1, 1, 1, 1, 0, 0},
					Memory{ResidentBytes: 1, VirtualBytes: 2, VmSwapBytes: 0}, Filedesc{40, 400}, 3, States{Sleeping: 1}),
			},
			GroupByName{
				"g1": Group{Counts: Counts{2, 2, 2, 2, 2, 2, 0, 0}, States: States{Running: 1, Sleeping: 1}, Wchans: msi{}, Procs: 2,
					Memory: Memory{ResidentBytes: 4, VirtualBytes: 6}, OldestStartTime: starttime, OpenFDs: 44, WorstFDratio: 0.1, NumThreads: 5},
			},
		}, {
			[]IDInfo{
				piinfost(p1, n1, Counts{4, 5, 6, 7, 8, 9, 0, 0},
					Memory{ResidentBytes: 1, VirtualBytes: 5, VmSwapBytes: 0}, Filedesc{4, 400}, 2, States{Running: 1}),
				piinfost(p2, n2, Counts{2, 2, 2, 2, 2, 2, 0, 0},
					Memory{ResidentBytes: 2, VirtualBytes: 4, VmSwapBytes: 0}, Filedesc{40, 400}, 3, States{Running: 1}),
			},
			GroupByName{
				"g1": Group{Counts: Counts{4, 4, 4, 4, 4, 4, 0, 0}, States: States{Running: 2}, Wchans: msi{}, Procs: 2,
					Memory: Memory{ResidentBytes: 3, VirtualBytes: 9}, OldestStartTime: starttime, OpenFDs: 44, WorstFDratio: 0.1, NumThreads: 5},
			},
		},
	}

	gr := NewGrouper(newNamer(n1), false, false, false, 0, false, false)
	for i, tc := range tests {
		got := rungroup(t, gr, procInfoIter(tc.procs...))
		if diff := cmp.Diff(got, tc.want); diff != "" {
			t.Errorf("%d: curgroups differs: (-got +want)\n%s", i, diff)
		}
	}
}

// TestGrouperNonDecreasing tests the disappearance of a process.  Its previous
// contribution to the counts should not go away when that happens if removeEmptyGroups is false.
func TestGrouperNonDecreasing(t *testing.T) {
	p1, p2 := 1, 2
	n1, n2 := "g1", "g1"
	starttime := time.Unix(0, 0).UTC()

	tests := []struct {
		procs []IDInfo
		want  GroupByName
	}{
		{
			[]IDInfo{
				piinfo(p1, n1, Counts{3, 4, 5, 6, 7, 8, 0, 0}, Memory{ResidentBytes: 3, VirtualBytes: 4, VmSwapBytes: 0}, Filedesc{4, 400}, 2),
				piinfo(p2, n2, Counts{1, 1, 1, 1, 1, 1, 0, 0}, Memory{ResidentBytes: 1, VirtualBytes: 2, VmSwapBytes: 0}, Filedesc{40, 400}, 3),
			},
			GroupByName{
				"g1": Group{Counts: Counts{}, States: States{}, Wchans: msi{}, Procs: 2, Memory: Memory{ResidentBytes: 4, VirtualBytes: 6}, OldestStartTime: starttime, OpenFDs: 44, WorstFDratio: 0.1, NumThreads: 5},
			},
		}, {
			[]IDInfo{
				piinfo(p1, n1, Counts{4, 5, 6, 7, 8, 9, 0, 0}, Memory{ResidentBytes: 1, VirtualBytes: 5, VmSwapBytes: 0}, Filedesc{4, 400}, 2),
			},
			GroupByName{
				"g1": Group{Counts: Counts{1, 1, 1, 1, 1, 1, 0, 0}, States: States{}, Wchans: msi{}, Procs: 1, Memory: Memory{ResidentBytes: 1, VirtualBytes: 5}, OldestStartTime: starttime, OpenFDs: 4, WorstFDratio: 0.01, NumThreads: 2},
			},
		}, {
			[]IDInfo{},
			GroupByName{
				"g1": Group{Counts: Counts{1, 1, 1, 1, 1, 1, 0, 0}, States: States{}, Wchans: nil, Procs: 0, Memory: Memory{}, OldestStartTime: time.Time{}},
			},
		},
	}

	gr := NewGrouper(newNamer(n1), false, false, false, 0, false, false)
	for i, tc := range tests {
		got := rungroup(t, gr, procInfoIter(tc.procs...))
		if diff := cmp.Diff(got, tc.want); diff != "" {
			t.Errorf("%d: curgroups differs: (-got +want)\n%s", i, diff)
		}
	}
}

// TestGrouperNonDecreasing tests the disappearance of a process.
// We want the group to disappear if removeEmptyGroups is true.
func TestGrouperRemoveEmptyGroups(t *testing.T) {
	p1, p2 := 1, 2
	n1, n2 := "g1", "g2"
	starttime := time.Unix(0, 0).UTC()

	tests := []struct {
		procs []IDInfo
		want  GroupByName
	}{
		{
			[]IDInfo{
				piinfo(p1, n1, Counts{3, 4, 5, 6, 7, 8, 0, 0}, Memory{ResidentBytes: 3, VirtualBytes: 4, VmSwapBytes: 0}, Filedesc{4, 400}, 2),
				piinfo(p2, n2, Counts{1, 1, 1, 1, 1, 1, 0, 0}, Memory{ResidentBytes: 1, VirtualBytes: 2, VmSwapBytes: 0}, Filedesc{40, 400}, 3),
			},
			GroupByName{
				n1: Group{Counts: Counts{}, States: States{}, Wchans: msi{}, Procs: 1, Memory: Memory{ResidentBytes: 3, VirtualBytes: 4}, OldestStartTime: starttime, OpenFDs: 4, WorstFDratio: 0.01, NumThreads: 2},
				n2: Group{Counts: Counts{}, States: States{}, Wchans: msi{}, Procs: 1, Memory: Memory{ResidentBytes: 1, VirtualBytes: 2}, OldestStartTime: starttime, OpenFDs: 40, WorstFDratio: 0.1, NumThreads: 3},
			},
		}, {
			[]IDInfo{
				piinfo(p1, n1, Counts{4, 5, 6, 7, 8, 9, 0, 0}, Memory{ResidentBytes: 1, VirtualBytes: 5, VmSwapBytes: 0}, Filedesc{4, 400}, 2),
			},
			GroupByName{
				n1: Group{Counts: Counts{1, 1, 1, 1, 1, 1, 0, 0}, States: States{}, Wchans: msi{}, Procs: 1, Memory: Memory{ResidentBytes: 1, VirtualBytes: 5}, OldestStartTime: starttime, OpenFDs: 4, WorstFDratio: 0.01, NumThreads: 2},
			},
		}, {
			[]IDInfo{},
			GroupByName{},
		},
	}

	gr := NewGrouper(newNamer(n1, n2), false, false, false, 0, false, true)
	for i, tc := range tests {
		got := rungroup(t, gr, procInfoIter(tc.procs...))
		if diff := cmp.Diff(got, tc.want); diff != "" {
			t.Errorf("%d: curgroups differs: (-got +want)\n%s", i, diff)
		}
	}
}

func TestGrouperThreads(t *testing.T) {
	p, n, tm := 1, "g1", time.Unix(0, 0).UTC()

	tests := []struct {
		proc IDInfo
		want GroupByName
	}{
		{
			piinfot(p, n, Counts{}, Memory{}, Filedesc{1, 1}, []Thread{
				{ThreadID(ID{p, 0}), "t1", Counts{1, 2, 3, 4, 5, 6, 0, 0}, "", States{}},
				{ThreadID(ID{p + 1, 0}), "t2", Counts{1, 1, 1, 1, 1, 1, 0, 0}, "", States{}},
			}),
			GroupByName{
				"g1": Group{Counts: Counts{}, States: States{}, Wchans: msi{}, Procs: 1, Memory: Memory{}, OldestStartTime: tm, OpenFDs: 1, WorstFDratio: 1, NumThreads: 2, Threads: []Threads{
					{Name: "t1", NumThreads: 1, Counts: Counts{}},
					{Name: "t2", NumThreads: 1, Counts: Counts{}},
				}},
			},
		}, {
			piinfot(p, n, Counts{}, Memory{}, Filedesc{1, 1}, []Thread{
				{ThreadID(ID{p, 0}), "t1", Counts{2, 3, 4, 5, 6, 7, 0, 0}, "", States{}},
				{ThreadID(ID{p + 1, 0}), "t2", Counts{2, 2, 2, 2, 2, 2, 0, 0}, "", States{}},
				{ThreadID(ID{p + 2, 0}), "t2", Counts{1, 1, 1, 1, 1, 1, 0, 0}, "", States{}},
			}),
			GroupByName{
				"g1": Group{Counts: Counts{}, States: States{}, Wchans: msi{}, Procs: 1, Memory: Memory{}, OldestStartTime: tm, OpenFDs: 1, WorstFDratio: 1, NumThreads: 3, Threads: []Threads{
					{Name: "t1", NumThreads: 1, Counts: Counts{1, 1, 1, 1, 1, 1, 0, 0}},
					{Name: "t2", NumThreads: 2, Counts: Counts{1, 1, 1, 1, 1, 1, 0, 0}},
				}},
			},
		}, {
			piinfot(p, n, Counts{}, Memory{}, Filedesc{1, 1}, []Thread{
				{ThreadID(ID{p + 1, 0}), "t2", Counts{4, 4, 4, 4, 4, 4, 0, 0}, "", States{}},
				{ThreadID(ID{p + 2, 0}), "t2", Counts{2, 3, 4, 5, 6, 7, 0, 0}, "", States{}},
			}),
			GroupByName{
				"g1": Group{Counts: Counts{}, States: States{}, Wchans: msi{}, Procs: 1, Memory: Memory{}, OldestStartTime: tm, OpenFDs: 1, WorstFDratio: 1, NumThreads: 2, Threads: []Threads{
					{Name: "t2", NumThreads: 2, Counts: Counts{4, 5, 6, 7, 8, 9, 0, 0}},
				}},
			},
		},
	}

	opts := cmpopts.SortSlices(lessThreads)
	gr := NewGrouper(newNamer(n), false, true, false, 0, false, false)
	for i, tc := range tests {
		got := rungroup(t, gr, procInfoIter(tc.proc))
		if diff := cmp.Diff(got, tc.want, opts); diff != "" {
			t.Errorf("%d: curgroups differs: (-got +want)\n%s", i, diff)
		}
	}
}
