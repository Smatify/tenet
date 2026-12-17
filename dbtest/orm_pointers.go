package dbtest

import (
	"context"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/smatify/tenet"
	"github.com/smatify/tenet/dbal"
)

func init() { Register(Case{"ORM/PointerFields", testORMPointerFields}) }

type ptNote struct {
	tenet.Entity `tenet:"table:pt_note"`
	ID           int64
	Title        *string `tenet:"length:50"`
	Count        *int64
	Due          *time.Time
	Version      int64 `tenet:"version"`
}

// testORMPointerFields saves a loaded entity after random edits of its
// pointer fields: a new pointer to the stored value or the stored value
// written through the loaded pointer is no change, so the version stays;
// any other value is written, also one written through the loaded pointer.
func testORMPointerFields(t *testing.T, db *dbal.DB) {
	ctx := context.Background()
	newEM := setupORM(t, db, ptNote{})
	note := &ptNote{}
	em := newEM()
	must(t, em.Persist(note))
	must(t, em.Flush(ctx))

	seed := uint64(time.Now().UnixNano())
	r := rand.New(rand.NewPCG(seed, seed))
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	titles := []string{"a", "b", "ab"}
	pick := func() (*string, *int64, *time.Time) {
		var s *string
		var n *int64
		var d *time.Time
		if i := r.IntN(4); i < len(titles) {
			v := titles[i]
			s = &v
		}
		if i := r.IntN(4); i < 3 {
			v := int64(i)
			n = &v
		}
		if i := r.IntN(4); i < 3 {
			v := base.Add(time.Duration(i) * time.Hour)
			d = &v
		}
		return s, n, d
	}

	for round := range 100 {
		em := newEM()
		got, err := tenet.Find[ptNote](ctx, em, note.ID)
		must(t, err)
		before := ptNote{Title: clonePtr(got.Title), Count: clonePtr(got.Count), Due: clonePtr(got.Due), Version: got.Version}
		title, count, due := pick()
		// Each field is set to the picked value through a new pointer or,
		// when both are set, written through the loaded one.
		inPlace := r.IntN(2) == 0
		if inPlace && got.Title != nil && title != nil {
			*got.Title = *title
		} else {
			got.Title = title
		}
		if inPlace && got.Count != nil && count != nil {
			*got.Count = *count
		} else {
			got.Count = count
		}
		if inPlace && got.Due != nil && due != nil {
			*got.Due = *due
		} else {
			got.Due = due
		}
		changed := !samePtr(before.Title, title) || !samePtr(before.Count, count) || !sameTime(before.Due, due)
		must(t, em.Flush(ctx))
		want := before.Version
		if changed {
			want++
		}
		if got.Version != want {
			t.Fatalf("seed %d, round %d: version %d after a save, want %d (changed %v, in place %v)", seed, round, got.Version, want, changed, inPlace)
		}
		must(t, em.Flush(ctx))
		if got.Version != want {
			t.Fatalf("seed %d, round %d: a second save moved the version to %d", seed, round, got.Version)
		}
		stored, err := tenet.Find[ptNote](ctx, newEM(), note.ID)
		must(t, err)
		if !samePtr(stored.Title, title) || !samePtr(stored.Count, count) || !sameTime(stored.Due, due) || stored.Version != want {
			t.Fatalf("seed %d, round %d: stored %v %v %v version %d, want %v %v %v version %d", seed, round,
				show(stored.Title), show(stored.Count), show(stored.Due), stored.Version, show(title), show(count), show(due), want)
		}
	}

	// A value written by WriteFields and then changed through its pointer
	// is written by the next flush.
	em = newEM()
	got, err := tenet.Find[ptNote](ctx, em, note.ID)
	must(t, err)
	written := "written"
	got.Title = &written
	must(t, em.WriteFields(ctx, got, "Title"))
	*got.Title = "after"
	must(t, em.Flush(ctx))
	stored, err := tenet.Find[ptNote](ctx, newEM(), note.ID)
	must(t, err)
	if show(stored.Title) != "after" {
		t.Fatalf("stored %v after WriteFields and a change through the pointer, want after", show(stored.Title))
	}
}

func samePtr[T comparable](a, b *T) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

func sameTime(a, b *time.Time) bool { return (a == nil) == (b == nil) && (a == nil || a.Equal(*b)) }

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func show[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}
