package main

import (
	"fmt"
	"io"

	"kule/internal/config"
	"kule/internal/state"
	"kule/internal/store"
)

const replayUsage = `kullanım: kulectl replay

Kayıtlı olayları durum makinesinden baştan geçirir ve sonucu görevlerin
şu anki durumuyla karşılaştırır. Hiçbir şeyi değiştirmez.
`

func replay(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		fmt.Fprint(stdout, replayUsage)
		return 0
	}
	paths, err := config.Locate()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	st, err := store.Open(paths.DB())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer st.Close()
	tasks, diffs, err := replayAll(st, stdout)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "%d görev oynatıldı, %d fark\n", tasks, diffs)
	if diffs > 0 {
		return 1
	}
	return 0
}

func replayAll(st *store.Store, stdout io.Writer) (tasks, diffs int, err error) {
	plans, err := st.Plans()
	if err != nil {
		return 0, 0, err
	}
	for _, p := range plans {
		list, err := st.Tasks(p.ID)
		if err != nil {
			return tasks, diffs, err
		}
		for _, t := range list {
			history, err := st.EventHistory(t.ID)
			if err != nil {
				return tasks, diffs, err
			}
			got := state.TaskState{Status: state.Blocked}
			for _, row := range history {
				ev, err := store.DecodeEvent(row)
				if err != nil {
					return tasks, diffs, fmt.Errorf("olay %d: %w", row.ID, err)
				}
				got, _ = state.Reduce(got, ev, row.ReceivedAt)
			}
			tasks++
			if got.Status != t.State.Status || got.Reason != t.State.Reason {
				diffs++
				fmt.Fprintf(stdout, "%s %s: kayıtlı %s/%s, oynatılan %s/%s\n", p.Name, t.Key, t.State.Status, t.State.Reason, got.Status, got.Reason)
			}
		}
	}
	return tasks, diffs, nil
}
