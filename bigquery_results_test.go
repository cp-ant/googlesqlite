package googlesqlite_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The files of testdata/bigquery hold expressions and queries with what
// BigQuery returned for them, as TO_JSON_STRING text.
const bigQueryResults = "testdata/bigquery"

type bigQueryCase struct {
	Expr   string   `json:"expr"`
	Result string   `json:"result"`
	Error  bool     `json:"error"`
	Query  string   `json:"query"`
	Rows   []string `json:"rows"`
}

func TestBigQueryResults(t *testing.T) {
	db, err := sql.Open("googlesqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	files, err := filepath.Glob(filepath.Join(bigQueryResults, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no files in %s", bigQueryResults)
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var cases []bigQueryCase
			if err := json.Unmarshal(text, &cases); err != nil {
				t.Fatal(err)
			}
			// Expressions share a query, which takes a fraction of the time.
			const together = 20
			var expressions []bigQueryCase
			for _, c := range cases {
				switch {
				case c.Query != "":
					checkBigQueryRows(t, db, c)
				case c.Error:
					if got, err := bigQueryExpressions(db, []bigQueryCase{c}); err == nil {
						t.Errorf("%s = %s, want an error", c.Expr, got[0])
					}
				default:
					expressions = append(expressions, c)
				}
			}
			for chunk := range slices.Chunk(expressions, together) {
				checkBigQueryExpressions(t, db, chunk)
			}
		})
	}
}

func checkBigQueryExpressions(t *testing.T, db *sql.DB, cases []bigQueryCase) {
	t.Helper()
	got, err := bigQueryExpressions(db, cases)
	if err != nil && len(cases) > 1 {
		for _, c := range cases {
			checkBigQueryExpressions(t, db, []bigQueryCase{c})
		}
		return
	}
	if err != nil {
		t.Errorf("%s: %v", cases[0].Expr, err)
		return
	}
	for i, c := range cases {
		if got[i] != c.Result {
			t.Errorf("%s = %s, want %s", c.Expr, got[i], c.Result)
		}
	}
}

func bigQueryExpressions(db *sql.DB, cases []bigQueryCase) ([]string, error) {
	columns := make([]string, len(cases))
	for i, c := range cases {
		columns[i] = fmt.Sprintf("TO_JSON_STRING(%s)", c.Expr)
	}
	results := make([]string, len(cases))
	dest := make([]any, len(cases))
	for i := range results {
		dest[i] = &results[i]
	}
	row := db.QueryRowContext(context.Background(), "SELECT "+strings.Join(columns, ", "))
	return results, row.Scan(dest...)
}

// checkBigQueryRows compares the rows of a query, in any order.
func checkBigQueryRows(t *testing.T, db *sql.DB, c bigQueryCase) {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), fmt.Sprintf("SELECT TO_JSON_STRING(t) FROM (%s) AS t", c.Query))
	if err != nil {
		t.Errorf("%s: %v", c.Query, err)
		return
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var row string
		if err := rows.Scan(&row); err != nil {
			t.Fatal(err)
		}
		got = append(got, row)
	}
	if err := rows.Err(); err != nil {
		t.Errorf("%s: %v", c.Query, err)
		return
	}
	slices.Sort(got)
	want := slices.Sorted(slices.Values(c.Rows))
	if !slices.Equal(got, want) {
		t.Errorf("%s =\n  %s\nwant\n  %s", c.Query, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}
