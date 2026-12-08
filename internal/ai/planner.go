package ai

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// warnAboutPlan puts a warning on a plan that will destroy or change something.
//
// The modal shows plan.Warning above the CQL it is about to run. The model can
// set one itself through the tool call, and for the operations that cannot be
// undone it should not be the only thing that does: this says so whether the
// model thought to or not.
//
// It was on a PlanValidator that only the unreachable half of this package
// ever called, so the warning never appeared.
func warnAboutPlan(plan *AIResult) {
	if plan == nil || plan.ReadOnly || plan.Warning != "" {
		return
	}

	switch strings.ToUpper(plan.Operation) {
	case "DROP", "TRUNCATE", "DELETE":
		plan.Warning = "This is a destructive operation that will permanently delete data"
	case "ALTER":
		plan.Warning = "This operation will modify the schema"
	}
}

// RenderCQL converts a validated plan to CQL
func RenderCQL(plan *AIResult) (string, error) {
	warnAboutPlan(plan)

	switch strings.ToUpper(plan.Operation) {
	case "SELECT":
		return renderSelect(plan)
	case "INSERT":
		return renderInsert(plan)
	case "UPDATE":
		return renderUpdate(plan)
	case "DELETE":
		return renderDelete(plan)
	case "CREATE":
		return renderCreate(plan)
	case "DROP":
		return renderDrop(plan)
	case "DESCRIBE":
		return renderDescribe(plan)
	default:
		return "", fmt.Errorf("unsupported operation: %s", plan.Operation)
	}
}

func renderSelect(plan *AIResult) (string, error) {
	// Validate table name - prevent wildcards
	if plan.Table == "" || plan.Table == "*" || strings.Contains(plan.Table, "*") {
		return "", fmt.Errorf("invalid table name: must specify an exact table name, not '%s'", plan.Table)
	}

	var sb strings.Builder

	// SELECT clause
	sb.WriteString("SELECT ")
	if len(plan.Columns) == 0 {
		sb.WriteString("*")
	} else {
		sb.WriteString(strings.Join(quoteColumns(plan.Columns), ", "))
	}

	// FROM clause
	sb.WriteString(" FROM ")
	sb.WriteString(qualifiedName(plan.Keyspace, plan.Table))

	// WHERE clause
	if len(plan.Where) > 0 {
		sb.WriteString(" WHERE ")
		conditions := make([]string, 0, len(plan.Where))
		for _, w := range plan.Where {
			conditions = append(conditions, renderWhereClause(w))
		}
		sb.WriteString(strings.Join(conditions, " AND "))
	}

	// GROUP BY clause
	if len(plan.GroupBy) > 0 {
		sb.WriteString(" GROUP BY ")
		sb.WriteString(strings.Join(quoteColumns(plan.GroupBy), ", "))
	}

	// ORDER BY clause
	if len(plan.OrderBy) > 0 {
		sb.WriteString(" ORDER BY ")
		orderClauses := make([]string, 0, len(plan.OrderBy))
		for _, o := range plan.OrderBy {
			orderClauses = append(orderClauses, fmt.Sprintf("%s %s", quoteColumn(o.Column), o.Order))
		}
		sb.WriteString(strings.Join(orderClauses, ", "))
	}

	// LIMIT clause
	if plan.Limit > 0 {
		fmt.Fprintf(&sb, " LIMIT %d", plan.Limit)
	}

	// ALLOW FILTERING
	if plan.AllowFiltering {
		sb.WriteString(" ALLOW FILTERING")
	}

	sb.WriteString(";")
	return sb.String(), nil
}

// renderInsert writes one INSERT for each row, in a BATCH when there are
// several.
func renderInsert(plan *AIResult) (string, error) {
	rows := plan.Rows
	if len(plan.Values) > 0 {
		rows = append([]map[string]any{plan.Values}, rows...)
	}
	if len(rows) == 0 {
		return "", fmt.Errorf("no values to insert")
	}

	table := qualifiedName(plan.Keyspace, plan.Table)
	inserts := make([]string, 0, len(rows))
	for i, row := range rows {
		if len(row) == 0 {
			return "", fmt.Errorf("row %d has no values to insert", i+1)
		}
		names := make([]string, 0, len(row))
		for col := range row {
			names = append(names, col)
		}
		sort.Strings(names)
		columns := make([]string, len(names))
		values := make([]string, len(names))
		for j, col := range names {
			columns[j] = quoteName(col)
			values[j] = formatValue(row[col])
		}
		inserts = append(inserts, fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s);",
			table, strings.Join(columns, ", "), strings.Join(values, ", ")))
	}

	if len(inserts) == 1 {
		return inserts[0], nil
	}
	return "BEGIN BATCH " + strings.Join(inserts, " ") + " APPLY BATCH;", nil
}

func renderUpdate(plan *AIResult) (string, error) {
	var sb strings.Builder
	sb.WriteString("UPDATE ")

	sb.WriteString(qualifiedName(plan.Keyspace, plan.Table))

	// SET clause
	if len(plan.Values) > 0 {
		sb.WriteString(" SET ")
		setClauses := make([]string, 0, len(plan.Values))
		for col, val := range plan.Values {
			setClauses = append(setClauses, fmt.Sprintf("%s = %s", quoteName(col), formatValue(val)))
		}
		sb.WriteString(strings.Join(setClauses, ", "))
	}

	// WHERE clause (required for UPDATE)
	if len(plan.Where) == 0 {
		return "", fmt.Errorf("WHERE clause is required for UPDATE")
	}

	sb.WriteString(" WHERE ")
	conditions := make([]string, 0, len(plan.Where))
	for _, w := range plan.Where {
		conditions = append(conditions, renderWhereClause(w))
	}
	sb.WriteString(strings.Join(conditions, " AND "))

	sb.WriteString(";")
	return sb.String(), nil
}

func renderDelete(plan *AIResult) (string, error) {
	var sb strings.Builder
	sb.WriteString("DELETE ")

	// Optional column specification
	if len(plan.Columns) > 0 {
		sb.WriteString(strings.Join(quoteColumns(plan.Columns), ", "))
		sb.WriteString(" ")
	}

	sb.WriteString("FROM ")
	sb.WriteString(qualifiedName(plan.Keyspace, plan.Table))

	// WHERE clause (required for DELETE)
	if len(plan.Where) == 0 {
		return "", fmt.Errorf("WHERE clause is required for DELETE")
	}

	sb.WriteString(" WHERE ")
	conditions := make([]string, 0, len(plan.Where))
	for _, w := range plan.Where {
		conditions = append(conditions, renderWhereClause(w))
	}
	sb.WriteString(strings.Join(conditions, " AND "))

	sb.WriteString(";")
	return sb.String(), nil
}

func renderCreate(plan *AIResult) (string, error) {
	var sb strings.Builder

	// Handle CREATE KEYSPACE
	if plan.Table == "" && plan.Keyspace != "" {
		fmt.Fprintf(&sb, "CREATE KEYSPACE %s", quoteName(plan.Keyspace))

		// Add WITH REPLICATION clause if options are provided
		if plan.Options != nil {
			if replication, ok := plan.Options["replication"]; ok {
				sb.WriteString(" WITH REPLICATION = ")
				// Convert replication object to map syntax
				if replMap, ok := replication.(map[string]any); ok {
					sb.WriteString(formatMapValue(replMap))
				} else {
					fmt.Fprintf(&sb, "%v", replication)
				}
			}
		}

		sb.WriteString(";")
		return sb.String(), nil
	}

	// Handle CREATE TABLE
	if plan.Table == "" {
		return "", fmt.Errorf("table or keyspace name required for CREATE")
	}

	sb.WriteString("CREATE TABLE ")

	sb.WriteString(qualifiedName(plan.Keyspace, plan.Table))

	if len(plan.Schema) > 0 {
		sb.WriteString(" (")
		cols := make([]string, 0, len(plan.Schema))
		for name, typ := range plan.Schema {
			if !strings.EqualFold(name, "PRIMARY KEY") {
				name = quoteName(name)
			}
			cols = append(cols, fmt.Sprintf("%s %s", name, typ))
		}
		sb.WriteString(strings.Join(cols, ", "))
		sb.WriteString(")")
	}

	sb.WriteString(";")
	return sb.String(), nil
}

func renderDrop(plan *AIResult) (string, error) {
	var sb strings.Builder
	sb.WriteString("DROP ")

	if plan.Table != "" {
		sb.WriteString("TABLE ")
		sb.WriteString(qualifiedName(plan.Keyspace, plan.Table))
	} else if plan.Keyspace != "" {
		fmt.Fprintf(&sb, "KEYSPACE %s", quoteName(plan.Keyspace))
	}

	sb.WriteString(";")
	return sb.String(), nil
}

func renderDescribe(plan *AIResult) (string, error) {
	var sb strings.Builder
	sb.WriteString("DESCRIBE ")

	// Handle different DESCRIBE targets
	tableUpper := strings.ToUpper(plan.Table)
	switch tableUpper {
	case "KEYSPACES":
		sb.WriteString("KEYSPACES")
	case "TABLES":
		sb.WriteString("TABLES")
		// If keyspace is specified, it will be handled by the outer logic
	case "CLUSTER":
		sb.WriteString("CLUSTER")
	case "SCHEMA":
		sb.WriteString("SCHEMA")
	default:
		// Describing a specific table or keyspace
		if plan.Table != "" {
			sb.WriteString("TABLE " + qualifiedName(plan.Keyspace, plan.Table))
		} else if plan.Keyspace != "" {
			fmt.Fprintf(&sb, "KEYSPACE %s", quoteName(plan.Keyspace))
		}
	}

	sb.WriteString(";")
	return sb.String(), nil
}

func renderWhereClause(w WhereClause) string {
	return fmt.Sprintf("%s %s %s", quoteColumn(w.Column), w.Operator, formatValue(w.Value))
}

func formatValue(v any) string {
	switch val := v.(type) {
	case string:
		// Escape single quotes in strings
		escaped := strings.ReplaceAll(val, "'", "''")
		return fmt.Sprintf("'%s'", escaped)
	case []any:
		// Handle IN clause values
		values := make([]string, len(val))
		for i, item := range val {
			values[i] = formatValue(item)
		}
		return fmt.Sprintf("(%s)", strings.Join(values, ", "))
	default:
		return fmt.Sprintf("%v", val)
	}
}

// formatMapValue formats a map as CQL map literal: {'key': 'value', 'key2': value2}
func formatMapValue(m map[string]any) string {
	if len(m) == 0 {
		return "{}"
	}

	pairs := make([]string, 0, len(m))
	for k, v := range m {
		var valueStr string
		switch val := v.(type) {
		case string:
			valueStr = fmt.Sprintf("'%s'", val)
		case map[string]any:
			// Nested map
			valueStr = formatMapValue(val)
		default:
			valueStr = fmt.Sprintf("%v", val)
		}
		pairs = append(pairs, fmt.Sprintf("'%s': %s", k, valueStr))
	}

	return fmt.Sprintf("{%s}", strings.Join(pairs, ", "))
}

// ParsePlanFromJSON parses a JSON plan from LLM response
func ParsePlanFromJSON(jsonStr string) (*AIResult, error) {
	var plan AIResult
	if err := json.Unmarshal([]byte(jsonStr), &plan); err != nil {
		return nil, fmt.Errorf("failed to parse plan: %v", err)
	}
	return &plan, nil
}
