package charts

import "fmt"

// Table is a format-independent table of chart data.
//
// Headers describes the columns and Rows contains one slice per row. A row
// may contain fewer cells than Headers; missing cells are rendered as empty
// values. Extra cells are retained and may be read through the methods below.
type Table struct {
	Headers []string
	Rows    [][]any
}

// NewTable creates an empty table with the supplied column headers.
func NewTable(headers ...string) *Table {
	return &Table{
		Headers: append([]string(nil), headers...),
		Rows:    make([][]any, 0),
	}
}

// NewTableFromRows creates a table from headers and rows.
func NewTableFromRows(headers []string, rows [][]any) *Table {
	table := NewTable(headers...)
	for _, row := range rows {
		table.Rows = append(table.Rows, append([]any(nil), row...))
	}
	return table
}

// AddColumn appends a column.
func (t *Table) AddColumn(header string) {
	t.Headers = append(t.Headers, header)
	for i := range t.Rows {
		t.Rows[i] = append(t.Rows[i], nil)
	}
}

// AddRow appends a row.
func (t *Table) AddRow(values ...any) {
	t.Rows = append(t.Rows, append([]any(nil), values...))
}

// ColumnCount returns the number of columns.
func (t *Table) ColumnCount() int {
	if t == nil {
		return 0
	}
	return len(t.Headers)
}

// RowCount returns the number of rows.
func (t *Table) RowCount() int {
	if t == nil {
		return 0
	}
	return len(t.Rows)
}

// Cell returns the value at row and column. Missing cells return nil.
func (t *Table) Cell(row, column int) (any, bool) {
	if t == nil || row < 0 || row >= len(t.Rows) ||
		column < 0 || column >= len(t.Rows[row]) {
		return nil, false
	}
	return t.Rows[row][column], true
}

// SetCell sets a value. It grows the table as needed.
func (t *Table) SetCell(row, column int, value any) {
	if t == nil || row < 0 || column < 0 {
		return
	}
	for len(t.Rows) <= row {
		t.Rows = append(t.Rows, nil)
	}
	for len(t.Headers) <= column {
		t.Headers = append(t.Headers, "")
	}
	for len(t.Rows[row]) <= column {
		t.Rows[row] = append(t.Rows[row], nil)
	}
	t.Rows[row][column] = value
}

// String converts a table cell to display text.
func (t *Table) String(row, column int) string {
	value, ok := t.Cell(row, column)
	if !ok || value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
