package mediafiles

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestTitleSlotNumbersReadsEpisodeAliases(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY, title_id INTEGER, numbers TEXT, air_date TEXT);
		CREATE TABLE slots (id INTEGER PRIMARY KEY, item_id INTEGER, state TEXT);
		INSERT INTO items VALUES (7, 1, '{"season":0,"episode":19,"aliases":[{"season":8,"episode":21,"tvdb_id":67890}]}', NULL);
		INSERT INTO slots VALUES (9, 7, 'in_library')`); err != nil {
		t.Fatal(err)
	}

	got, err := TitleSlotNumbers(context.Background(), db, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].MatchesEpisode(8, 21) || len(got[0].Aliases) != 1 || got[0].Aliases[0].TVDBID != 67890 {
		t.Fatalf("aliases not read from item numbers: %+v", got)
	}
}
