package postgres

import (
	"sync"

	"github.com/jackc/pgx/v5/pgtype"
)

// TextArray scans a TEXT[] column into a []string. Before Go 1.27,
// database/sql can't: pgx's stdlib driver hands it the array's text form,
// which only a pgtype.Map knows how to decode. A Map caches plans in plain
// maps, so the shared one is guarded by a mutex.
type TextArray []string

var (
	arrayTypesMu sync.Mutex
	arrayTypes   = pgtype.NewMap()
)

func (a *TextArray) Scan(src any) error {
	arrayTypesMu.Lock()
	defer arrayTypesMu.Unlock()
	return arrayTypes.SQLScanner((*[]string)(a)).Scan(src)
}
