package tile_test

import (
	"log"
	"quartiles/data"
	"quartiles/tile"
	"testing"
)

func contains(haystack []tile.Tiles, needle tile.Tiles) bool {
haystack:
	for _, t := range haystack {
		for i, s := range needle {
			if t[i] != s {
				continue haystack
			}
		}
		return true
	}
	return false
}

func TestTileEachPermutation(t *testing.T) {
	tbl := TBLogger{t}
	log.SetOutput(tbl)
	subject := tile.Tiles{
		`A`, `B`, `C`, `D`,
	}
	perms := make([]tile.Tiles, 0, 24)
	cb := func() error {
		t.Logf(`%+v`, subject)
		ts := make(tile.Tiles, 4)
		copy(ts, subject)
		perms = append(perms, ts)
		return nil
	}
	if err := subject.EachPermutation(cb); err != nil {
		t.Error(err)
	}
	for _, perm := range []tile.Tiles{
		{`A`, `B`, `C`, `D`},
		{`A`, `B`, `D`, `C`},
		{`A`, `C`, `B`, `D`},
		{`A`, `C`, `D`, `B`},
		{`A`, `D`, `B`, `C`},
		{`A`, `D`, `C`, `B`},

		{`B`, `A`, `C`, `D`},
		{`B`, `A`, `D`, `C`},
		{`B`, `C`, `A`, `D`},
		{`B`, `C`, `D`, `A`},
		{`B`, `D`, `A`, `C`},
		{`B`, `D`, `C`, `A`},

		{`C`, `A`, `B`, `D`},
		{`C`, `A`, `D`, `B`},
		{`C`, `B`, `A`, `D`},
		{`C`, `B`, `D`, `A`},
		{`C`, `D`, `A`, `B`},
		{`C`, `D`, `B`, `A`},

		{`D`, `A`, `B`, `C`},
		{`D`, `A`, `C`, `B`},
		{`D`, `B`, `A`, `C`},
		{`D`, `B`, `C`, `A`},
		{`D`, `C`, `A`, `B`},
		{`D`, `C`, `B`, `A`},
	} {
		if !contains(perms, perm) {
			t.Errorf(`unable to find permutation %+v`, perm)
		}
	}
}

func TestExamplePuzzle(t *testing.T) {
	// tbl := TBLogger{t}
	// log.SetOutput(tbl)
	tiles := tile.Tiles{
		`fri`, `vo`, `mon`, `sw`,
		`lo`, `thu`, `rd`, `nt`,
		`al`, `con`, `lit`, `nder`,
		`ies`, `ba`, `tue`, `sti`,
		`bi`, `gam`, `wed`, `ck`,
	}
	t.Log(tiles)
	matches, err := tiles.FindAllIn(data.Words)
	if err != nil {
		t.Fatal(err.Error())
	}
	for _, w := range matches {
		t.Log(w)
	}
}

type TBLogger struct {
	testing.TB
}

func (t TBLogger) Write(buff []byte) (int, error) {
	t.TB.Helper()
	t.TB.Logf(`Log: %s`, string(buff))
	return len(buff), nil
}
