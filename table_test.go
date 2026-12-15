package charts

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestTableBasics(t *testing.T) {
	table := NewTable("Name", "Value")
	table.AddRow("A & B", 10)
	table.AddRow("C", 20)

	if got := table.ColumnCount(); got != 2 {
		t.Fatalf("ColumnCount() = %d, want 2", got)
	}
	if got := table.RowCount(); got != 2 {
		t.Fatalf("RowCount() = %d, want 2", got)
	}
	if got := table.String(0, 0); got != "A & B" {
		t.Fatalf("String(0, 0) = %q", got)
	}
}

func TestTableSVG(t *testing.T) {
	table := NewTable("<Name>", "Value")
	table.AddRow("A&B", 12)

	var output bytes.Buffer
	if err := table.WriteSVG(&output, DefaultSVGTableStyle()); err != nil {
		t.Fatal(err)
	}
	svg := output.String()
	for _, want := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg"`,
		"&lt;Name&gt;",
		"A&amp;B",
		"12",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG does not contain %q", want)
		}
	}
}

func TestNilTableSVG(t *testing.T) {
	var table *Table
	if _, err := table.SVG(DefaultSVGTableStyle()); err == nil {
		t.Fatal("nil table SVG should return an error")
	}
}

func TestTableBarChart(t *testing.T) {
	table := NewTable("Name", "Value")
	table.AddRow("A&B", 12)
	table.AddRow("C", 20)

	style := DefaultBarChartStyle()
	style.Title = "Sales"
	svg, err := table.BarChart(style)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg"`,
		"Sales",
		"A&amp;B",
		">12</text>",
		">20</text>",
		`<rect`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG does not contain %q", want)
		}
	}
}

func TestMaximumBarValueLabelIsAboveBar(t *testing.T) {
	table := NewTable("Name", "Value")
	table.AddRow("A", 16)

	style := DefaultBarChartStyle()
	style.Title = "Sales"
	svg, err := table.BarChart(style)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(svg, `y="72.000" fill="#111827"`) ||
		!strings.Contains(svg, `text-anchor="middle">16</text>`) {
		t.Fatal("maximum value label should be above the bar, not inside it")
	}
}

func TestWriteSVGDispatchesBarChartStyle(t *testing.T) {
	table := NewTable("Name", "Value")
	table.AddRow("A", 12)

	var output bytes.Buffer
	if err := table.WriteSVG(&output, DefaultBarChartStyle()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), `<svg xmlns="http://www.w3.org/2000/svg"`) {
		t.Fatal("WriteSVG did not render a bar chart")
	}
}

func TestBarChartLabelOptions(t *testing.T) {
	table := NewTable("Name", "Value")
	for i := 0; i < 6; i++ {
		table.AddRow(fmt.Sprintf("label-%d", i), i+100)
	}

	style := DefaultBarChartStyle()
	style.ShowLabels = false
	svg, err := table.BarChart(style)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(svg, `text-anchor="middle">label-0</text>`) {
		t.Fatal("ShowLabels=false should hide bar labels")
	}

	style.ShowLabels = true
	style.LabelInterval = 2
	svg, err = table.BarChart(style)
	if err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"label-0", "label-2", "label-4", "label-5"} {
		if !strings.Contains(svg, `text-anchor="middle">`+label+`</text>`) {
			t.Errorf("expected label %q", label)
		}
	}
	if strings.Contains(svg, `text-anchor="middle">label-1</text>`) ||
		strings.Contains(svg, `text-anchor="middle">label-3</text>`) {
		t.Fatal("LabelInterval should suppress intermediate labels")
	}
}

func TestBarChartRotatedLabels(t *testing.T) {
	table := NewTable("Name", "Value")
	table.AddRow("January", 100)

	style := DefaultBarChartStyle()
	style.LabelAngle = 45
	svg, err := table.BarChart(style)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, `text-anchor="start" transform="rotate(45.000`) {
		t.Fatal("LabelAngle should rotate x-axis labels clockwise around their starts")
	}
}

func TestSVGBackgroundColor(t *testing.T) {
	table := NewTable("Name", "Value")

	defaultTableStyle := DefaultSVGTableStyle()
	defaultTableSVG, err := table.SVG(defaultTableStyle)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(defaultTableSVG, `width="800.000" height="600.000" fill=`) {
		t.Fatal("default table SVG should remain transparent")
	}

	tableStyle := DefaultSVGTableStyle()
	tableStyle.Background = "#123456"
	tableSVG, err := table.SVG(tableStyle)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tableSVG, `fill="#123456"`) {
		t.Fatal("table SVG does not use the configured background")
	}

	barStyle := DefaultBarChartStyle()
	barStyle.Background = "#abcdef"
	barSVG, err := table.SVG(barStyle)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(barSVG, `fill="#abcdef"`) {
		t.Fatal("bar chart SVG does not use the configured background")
	}
}

func TestTableBarChartRejectsNonNumericValue(t *testing.T) {
	table := NewTable("Name", "Value")
	table.AddRow("A", "not a number")

	if _, err := table.BarChart(DefaultBarChartStyle()); err == nil {
		t.Fatal("non-numeric bar chart value should return an error")
	}
}
