package ai

import (
	"regexp"
	"strings"
)

// unquotedName is a name Cassandra reads as written when it is not quoted.
// Anything else, "Test" for one, is folded to lower case unless quoted.
var unquotedName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// reservedWords cannot be used as names unless quoted. Quoting a word that did
// not need it changes nothing, so the list errs on the long side.
var reservedWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`
		add allow alter and apply asc authorize batch begin between by
		columnfamily create default delete desc describe drop entries execute
		from full grant if in index infinity insert into is keyspace limit
		materialized mbean mbeans modify nan norecursive not null of on or
		order primary rename replace revoke schema select set table to token
		truncate unlogged unset update use using view where with`) {
		reservedWords[w] = true
	}
}

// quoteName writes a keyspace, table or column name so that Cassandra reads it
// as given: in double quotes, with any quote in it doubled, when it is not all
// lower case or is a reserved word. A name the model already quoted is left
// alone.
func quoteName(name string) string {
	if isQuoted(name) || (unquotedName.MatchString(name) && !reservedWords[name]) {
		return name
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// quoteColumn is quoteName for something in a column's place, which the model
// can fill with an expression ("*", "COUNT(*)", "writetime(email)", "id AS
// key"). Those are written as given.
func quoteColumn(column string) string {
	if strings.ContainsAny(column, "()* ") {
		return column
	}
	return quoteName(column)
}

func quoteColumns(columns []string) []string {
	out := make([]string, len(columns))
	for i, c := range columns {
		out[i] = quoteColumn(c)
	}
	return out
}

// qualifiedName is keyspace.table, or table alone when there is no keyspace.
func qualifiedName(keyspace, table string) string {
	if keyspace == "" {
		return quoteName(table)
	}
	return quoteName(keyspace) + "." + quoteName(table)
}

func isQuoted(name string) bool {
	return len(name) >= 2 && name[0] == '"' && name[len(name)-1] == '"'
}

// unquote is the name inside quotes the model put around it.
func unquote(name string) string {
	if !isQuoted(name) {
		return name
	}
	return strings.ReplaceAll(name[1:len(name)-1], `""`, `"`)
}

// spelledAs is the name among known that name means: itself if it is there,
// or the one name that differs from it only in case. Otherwise it is name, and
// Cassandra will say what is wrong with it.
func spelledAs(name string, known []string) string {
	plain := unquote(name)
	var match string
	matches := 0
	for _, k := range known {
		if k == plain {
			return k
		}
		if strings.EqualFold(k, plain) {
			match = k
			matches++
		}
	}
	if matches == 1 {
		return match
	}
	return name
}

// useSchemaSpelling puts the schema's own spelling on the names in a plan. A
// model that read "Test" in the schema often writes test, which Cassandra
// takes for another keyspace. The names of something a CREATE makes are not
// in the schema yet, and are left as the model wrote them.
func (ai *AI) useSchemaSpelling(plan *AIResult) {
	if ai == nil || ai.cache == nil || plan == nil || plan.Keyspace == "" {
		return
	}
	ai.cache.Mu.RLock()
	defer ai.cache.Mu.RUnlock()

	creating := strings.EqualFold(plan.Operation, "CREATE")
	if creating && plan.Table == "" {
		return
	}
	plan.Keyspace = spelledAs(plan.Keyspace, ai.cache.Keyspaces)
	if creating || plan.Table == "" {
		return
	}

	tables := make([]string, 0, len(ai.cache.Tables[plan.Keyspace]))
	for _, t := range ai.cache.Tables[plan.Keyspace] {
		tables = append(tables, t.TableName)
	}
	plan.Table = spelledAs(plan.Table, tables)

	cols := ai.cache.Columns[plan.Keyspace][plan.Table]
	columns := make([]string, 0, len(cols))
	for _, c := range cols {
		columns = append(columns, c.Name)
	}
	column := func(name string) string { return spelledAs(name, columns) }

	for i := range plan.Columns {
		plan.Columns[i] = column(plan.Columns[i])
	}
	for i := range plan.GroupBy {
		plan.GroupBy[i] = column(plan.GroupBy[i])
	}
	for i := range plan.Where {
		plan.Where[i].Column = column(plan.Where[i].Column)
	}
	for i := range plan.OrderBy {
		plan.OrderBy[i].Column = column(plan.OrderBy[i].Column)
	}
	plan.Values = respellKeys(plan.Values, column)
	for i := range plan.Rows {
		plan.Rows[i] = respellKeys(plan.Rows[i], column)
	}
}

func respellKeys(m map[string]any, spell func(string) string) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[spell(k)] = v
	}
	return out
}
