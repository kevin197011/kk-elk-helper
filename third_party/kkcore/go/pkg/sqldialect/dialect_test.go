// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package sqldialect_test

import (
	"testing"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/sqldialect"
)

type named struct{ name string }

func (n named) DriverName() string { return n.name }

func TestIsSQLitePostgres(t *testing.T) {
	if !sqldialect.IsSQLite("sqlite") || !sqldialect.IsSQLite("SQLite3") {
		t.Fatal("sqlite drivers")
	}
	if sqldialect.IsSQLite("postgres") || sqldialect.IsSQLite("pgx") {
		t.Fatal("postgres must not look like sqlite")
	}
	if !sqldialect.IsPostgres("pgx") || !sqldialect.IsPostgres("postgres") {
		t.Fatal("postgres drivers")
	}
}

func TestIsSQLiteDBFromDriverName(t *testing.T) {
	if !sqldialect.IsSQLiteDB(named{name: "sqlite"}) {
		t.Fatal("want sqlite")
	}
	if sqldialect.IsSQLiteDB(named{name: "postgres"}) {
		t.Fatal("postgres must be false")
	}
	if sqldialect.IsSQLiteDB(struct{}{}) {
		t.Fatal("no DriverName → false (do not probe)")
	}
}
