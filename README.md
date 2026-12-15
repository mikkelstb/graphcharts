# Charts

A general Go library for chart data and SVG output. The foundational `Table`
type stores headers and rows independently of any rendering format.

```go
table := charts.NewTable("Name", "Value")
table.AddRow("A", 10)
table.AddRow("B", 20)

svg, err := table.SVG(charts.DefaultSVGTableStyle())
```

Call `table.WriteSVG(w, style)` to stream any supported SVG style directly to
an `io.Writer`.

## Bar charts

![Example bar chart](cmd/importchart/test.svg)

The first column is used for labels and the second column for numeric values by
default. Configure those columns and the chart appearance with
`BarChartStyle`.

```go
table := charts.NewTable("Product", "Sales")
table.AddRow("A", 12)
table.AddRow("B", 20)

style := charts.DefaultBarChartStyle()
style.Title = "Quarterly sales"
style.BarFill = "#2563eb"
style.Background = "#f8fafc"
style.LabelInterval = 1
style.LabelAngle = 45
// style.ShowLabels = false
style.LabelColumn = 0
style.ValueColumn = 1

svg, err := table.BarChart(style)
```

`Table.WriteSVG` and `Table.SVG` accept either `SVGTableStyle` or
`BarChartStyle`, so the same entry point can dispatch to the selected chart:

```go
err := table.WriteSVG(w, style)
svg, err := table.SVG(style)
```
