package ai

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/axonops/cqlai/pkg/db"
)

func TestQuoteName(t *testing.T) {
	for name, want := range map[string]string{
		"orders":      "orders",
		"order_items": "order_items",
		"Test":        `"Test"`,
		"select":      `"select"`,
		"KEYSPACE":    `"KEYSPACE"`,
		"2fa":         `"2fa"`,
		`say"hi`:      `"say""hi"`,
		`"Test"`:      `"Test"`,
	} {
		assert.Equal(t, want, quoteName(name), "%s", name)
	}
}

func TestAnExpressionInAColumnsPlaceIsWrittenAsGiven(t *testing.T) {
	for _, expr := range []string{"*", "COUNT(*)", "writetime(email)", "id AS key"} {
		assert.Equal(t, expr, quoteColumn(expr))
	}
	assert.Equal(t, `"Email"`, quoteColumn("Email"))
}

func TestRenderCQLQuotesNamesThatNeedIt(t *testing.T) {
	where := []WhereClause{{Column: "Id", Operator: "=", Value: 1}}
	for _, tc := range []struct {
		name string
		plan AIResult
		want string
	}{
		{"SELECT", AIResult{Operation: "SELECT", Keyspace: "Test", Table: "Addresses",
			Columns: []string{"select", "postcode", "COUNT(*)"}, Where: where,
			GroupBy: []string{"Id"}, OrderBy: []OrderClause{{Column: "Created", Order: "DESC"}}},
			`SELECT "select", postcode, COUNT(*) FROM "Test"."Addresses" WHERE "Id" = 1 GROUP BY "Id" ORDER BY "Created" DESC;`},
		{"INSERT", AIResult{Operation: "INSERT", Keyspace: "Test", Table: "addresses",
			Values: map[string]any{"from": "a", "Id": 1}},
			`INSERT INTO "Test".addresses ("Id", "from") VALUES (1, 'a');`},
		{"UPDATE", AIResult{Operation: "UPDATE", Keyspace: "Test", Table: "addresses",
			Values: map[string]any{"from": "b"}, Where: where},
			`UPDATE "Test".addresses SET "from" = 'b' WHERE "Id" = 1;`},
		{"DELETE", AIResult{Operation: "DELETE", Keyspace: "Test", Table: "addresses",
			Columns: []string{"Email"}, Where: where},
			`DELETE "Email" FROM "Test".addresses WHERE "Id" = 1;`},
		{"CREATE KEYSPACE", AIResult{Operation: "CREATE", Keyspace: "Test"}, `CREATE KEYSPACE "Test";`},
		{"CREATE TABLE", AIResult{Operation: "CREATE", Keyspace: "Test", Table: "Notes",
			Schema: map[string]string{"Id": "int PRIMARY KEY"}},
			`CREATE TABLE "Test"."Notes" ("Id" int PRIMARY KEY);`},
		{"DROP TABLE", AIResult{Operation: "DROP", Keyspace: "Test", Table: "Notes"}, `DROP TABLE "Test"."Notes";`},
		{"DROP KEYSPACE", AIResult{Operation: "DROP", Keyspace: "Test"}, `DROP KEYSPACE "Test";`},
		{"DESCRIBE TABLE", AIResult{Operation: "DESCRIBE", Keyspace: "Test", Table: "Notes"}, `DESCRIBE TABLE "Test"."Notes";`},
		{"DESCRIBE KEYSPACE", AIResult{Operation: "DESCRIBE", Keyspace: "Test"}, `DESCRIBE KEYSPACE "Test";`},
		{"DESCRIBE KEYSPACES", AIResult{Operation: "DESCRIBE", Table: "keyspaces"}, `DESCRIBE KEYSPACES;`},
		{"names that need nothing", AIResult{Operation: "SELECT", Keyspace: "shop", Table: "orders"},
			`SELECT * FROM shop.orders;`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := tc.plan
			cql, err := RenderCQL(&plan)
			require.NoError(t, err)
			assert.Equal(t, tc.want, cql)
		})
	}
}

func TestAnInsertOfSeveralRowsIsABatch(t *testing.T) {
	plan := &AIResult{Operation: "INSERT", Keyspace: "Test", Table: "addresses", Rows: []map[string]any{
		{"id": 1, "postcode": "97477"},
		{"id": 2, "postcode": "10001"},
	}}
	cql, err := RenderCQL(plan)
	require.NoError(t, err)
	assert.Equal(t, `BEGIN BATCH `+
		`INSERT INTO "Test".addresses (id, postcode) VALUES (1, '97477'); `+
		`INSERT INTO "Test".addresses (id, postcode) VALUES (2, '10001'); `+
		`APPLY BATCH;`, cql)

	one := &AIResult{Operation: "INSERT", Table: "addresses", Rows: []map[string]any{{"id": 1}}}
	cql, err = RenderCQL(one)
	require.NoError(t, err)
	assert.Equal(t, `INSERT INTO addresses (id) VALUES (1);`, cql)

	_, err = RenderCQL(&AIResult{Operation: "INSERT", Table: "addresses", Rows: []map[string]any{{"id": 1}, {}}})
	assert.Error(t, err, "an empty row")
}

func TestAnInsertPlanIsCheckedForRows(t *testing.T) {
	base := SubmitQueryPlanParams{Operation: "INSERT", Table: "addresses"}

	noRows := base
	assert.Error(t, noRows.Validate(), "neither values nor rows")

	both := base
	both.Values = map[string]any{"id": 1}
	both.Rows = []map[string]any{{"id": 2}}
	assert.Error(t, both.Validate(), "values and rows")

	empty := base
	empty.Rows = []map[string]any{{"id": 1}, {}}
	assert.Error(t, empty.Validate(), "an empty row")

	rows := base
	rows.Rows = []map[string]any{{"id": 1}, {"id": 2}}
	require.NoError(t, rows.Validate())
	assert.Len(t, rows.ToQueryPlan().Rows, 2)
}

// schemaWith is a cache holding keyspace.table with the columns given.
func schemaWith(t *testing.T, keyspaces map[string]map[string][]string) *AI {
	t.Helper()
	cache := &db.SchemaCache{
		Tables:      map[string][]db.CachedTableInfo{},
		Columns:     map[string]map[string][]db.ColumnInfo{},
		SearchIndex: &db.SearchIndex{TableTokens: map[string][]string{}},
	}
	for ks, tables := range keyspaces {
		cache.Keyspaces = append(cache.Keyspaces, ks)
		cache.Columns[ks] = map[string][]db.ColumnInfo{}
		for table, columns := range tables {
			var cols []db.ColumnInfo
			for _, c := range columns {
				cols = append(cols, db.ColumnInfo{Name: c, DataType: "text"})
			}
			cache.Tables[ks] = append(cache.Tables[ks], db.CachedTableInfo{TableInfo: db.TableInfo{
				KeyspaceName: ks, TableName: table, Columns: cols,
			}})
			cache.Columns[ks][table] = cols
		}
	}
	ai, err := NewAIFromCache(nil, cache)
	require.NoError(t, err)
	return ai
}

func TestNamesTakeTheSchemasSpelling(t *testing.T) {
	ai := schemaWith(t, map[string]map[string][]string{
		"Test": {"Addresses": {"Id", "postcode", `say"hi`}},
	})
	plan := &AIResult{
		Operation: "SELECT", Keyspace: "test", Table: "ADDRESSES",
		Columns: []string{"id", "POSTCODE", `SAY"HI`, "COUNT(*)", "nope"},
		Where:   []WhereClause{{Column: "id", Operator: "=", Value: 1}},
		OrderBy: []OrderClause{{Column: "Postcode", Order: "ASC"}},
	}
	ai.useSchemaSpelling(plan)
	cql, err := RenderCQL(plan)
	require.NoError(t, err)
	assert.Equal(t, `SELECT "Id", postcode, "say""hi", COUNT(*), nope FROM "Test"."Addresses" WHERE "Id" = 1 ORDER BY postcode ASC;`, cql)

	insert := &AIResult{Operation: "INSERT", Keyspace: "TEST", Table: "addresses",
		Rows: []map[string]any{{"ID": 1}, {"id": 2}}}
	ai.useSchemaSpelling(insert)
	assert.Equal(t, []map[string]any{{"Id": 1}, {"Id": 2}}, insert.Rows)
}

func TestASpellingTheSchemaCannotSettleIsLeftAlone(t *testing.T) {
	ai := schemaWith(t, map[string]map[string][]string{
		"Test": {"t": {"id"}},
		"test": {"t": {"id"}},
	})

	exact := &AIResult{Operation: "SELECT", Keyspace: "test", Table: "t"}
	ai.useSchemaSpelling(exact)
	assert.Equal(t, "test", exact.Keyspace, "the name as written is in the schema")

	neither := &AIResult{Operation: "SELECT", Keyspace: "TEST", Table: "t"}
	ai.useSchemaSpelling(neither)
	assert.Equal(t, "TEST", neither.Keyspace, "two names differ from it only in case")
}

func TestWhatACreateMakesKeepsTheModelsSpelling(t *testing.T) {
	ai := schemaWith(t, map[string]map[string][]string{"Test": {"notes": {"id"}}})

	table := &AIResult{Operation: "CREATE", Keyspace: "test", Table: "Notes"}
	ai.useSchemaSpelling(table)
	assert.Equal(t, "Test", table.Keyspace, "the keyspace it goes in exists")
	assert.Equal(t, "Notes", table.Table)

	keyspace := &AIResult{Operation: "CREATE", Keyspace: "TEST"}
	ai.useSchemaSpelling(keyspace)
	assert.Equal(t, "TEST", keyspace.Keyspace)
}
