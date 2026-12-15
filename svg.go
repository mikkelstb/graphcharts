package charts

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// SVGStyle is a style supported by Table.SVG and Table.WriteSVG.
type SVGStyle interface {
	svgStyle()
}

// SVGTableStyle controls the visual appearance of an SVG table.
type SVGTableStyle struct {
	Width       float64
	Height      float64
	Background  string
	CellPadding float64
	FontSize    float64
	HeaderFill  string
	HeaderText  string
	CellFill    string
	CellText    string
	GridStroke  string
}

func (SVGTableStyle) svgStyle() {}

// DefaultSVGTableStyle returns the default dimensions and colors.
func DefaultSVGTableStyle() SVGTableStyle {
	return SVGTableStyle{
		Width:       800,
		Height:      600,
		Background:  "",
		CellPadding: 12,
		FontSize:    14,
		HeaderFill:  "#e5e7eb",
		HeaderText:  "#111827",
		CellFill:    "#ffffff",
		CellText:    "#111827",
		GridStroke:  "#9ca3af",
	}
}

// SVG renders the table as an SVG document.
func (t *Table) SVG(style SVGStyle) (string, error) {
	var output bytes.Buffer
	if err := t.WriteSVG(&output, style); err != nil {
		return "", err
	}
	return output.String(), nil
}

// WriteSVG writes the table as an SVG document.
func (t *Table) WriteSVG(w io.Writer, style SVGStyle) error {
	switch style := style.(type) {
	case SVGTableStyle:
		return t.writeTableSVG(w, style)
	case *SVGTableStyle:
		if style == nil {
			return fmt.Errorf("charts: SVG table style is nil")
		}
		return t.writeTableSVG(w, *style)
	case BarChartStyle:
		return t.WriteBarChart(w, style)
	case *BarChartStyle:
		if style == nil {
			return fmt.Errorf("charts: SVG bar chart style is nil")
		}
		return t.WriteBarChart(w, *style)
	default:
		return fmt.Errorf("charts: unsupported SVG style %T", style)
	}
}

func (t *Table) writeTableSVG(w io.Writer, style SVGTableStyle) error {
	if t == nil {
		return fmt.Errorf("charts: cannot render a nil table")
	}
	if w == nil {
		return fmt.Errorf("charts: SVG output writer is nil")
	}
	if style.Width <= 0 || style.Height <= 0 {
		return fmt.Errorf("charts: SVG width and height must be positive")
	}

	columns := t.ColumnCount()
	if columns == 0 {
		columns = 1
	}
	rowCount := t.RowCount() + 1
	cellWidth := style.Width / float64(columns)
	cellHeight := style.Height / float64(rowCount)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.3f" height="%.3f" viewBox="0 0 %.3f %.3f">`,
		style.Width, style.Height, style.Width, style.Height)
	b.WriteByte('\n')
	if style.Background != "" {
		fmt.Fprintf(&b, `  <rect x="0" y="0" width="%.3f" height="%.3f" fill="%s"/>`+"\n",
			style.Width, style.Height, escapeAttribute(style.Background))
	}

	for column := 0; column < columns; column++ {
		x := float64(column) * cellWidth
		fmt.Fprintf(&b, `  <rect x="%.3f" y="0" width="%.3f" height="%.3f" fill="%s" stroke="%s"/>`+"\n",
			x, cellWidth, cellHeight, escapeAttribute(style.HeaderFill), escapeAttribute(style.GridStroke))

		header := ""
		if column < len(t.Headers) {
			header = t.Headers[column]
		}
		fmt.Fprintf(&b, `  <text x="%.3f" y="%.3f" fill="%s" font-family="sans-serif" font-size="%.3f" font-weight="bold" dominant-baseline="middle">%s</text>`+"\n",
			x+style.CellPadding, cellHeight/2, escapeAttribute(style.HeaderText), style.FontSize, escapeText(header))
	}

	for row := 0; row < t.RowCount(); row++ {
		y := float64(row+1) * cellHeight
		for column := 0; column < columns; column++ {
			x := float64(column) * cellWidth
			fmt.Fprintf(&b, `  <rect x="%.3f" y="%.3f" width="%.3f" height="%.3f" fill="%s" stroke="%s"/>`+"\n",
				x, y, cellWidth, cellHeight, escapeAttribute(style.CellFill), escapeAttribute(style.GridStroke))
			fmt.Fprintf(&b, `  <text x="%.3f" y="%.3f" fill="%s" font-family="sans-serif" font-size="%.3f" dominant-baseline="middle">%s</text>`+"\n",
				x+style.CellPadding, y+cellHeight/2, escapeAttribute(style.CellText), style.FontSize, escapeText(t.String(row, column)))
		}
	}

	b.WriteString("</svg>\n")
	_, err := io.WriteString(w, b.String())
	return err
}

// BarChartStyle controls the visual appearance of a vertical bar chart.
type BarChartStyle struct {
	Width         float64
	Height        float64
	Background    string
	Margin        float64
	LabelColumn   int
	ValueColumn   int
	BarPadding    float64
	FontSize      float64
	BarFill       string
	LabelText     string
	GridStroke    string
	Title         string
	ShowValues    bool
	ShowGrid      bool
	ShowLabels    bool
	LabelInterval int
	LabelAngle    float64
	MaxValue      float64
	MinValue      float64
}

func (BarChartStyle) svgStyle() {}

// DefaultBarChartStyle returns default bar-chart dimensions and colors.
func DefaultBarChartStyle() BarChartStyle {
	return BarChartStyle{
		Width:         800,
		Height:        600,
		Background:    "",
		Margin:        64,
		LabelColumn:   0,
		ValueColumn:   1,
		BarPadding:    12,
		FontSize:      14,
		BarFill:       "#2563eb",
		LabelText:     "#111827",
		GridStroke:    "#d1d5db",
		ShowValues:    true,
		ShowGrid:      true,
		ShowLabels:    true,
		LabelInterval: 1,
		LabelAngle:    0,
	}
}

// BarChart renders the table as a vertical SVG bar chart.
func (t *Table) BarChart(style BarChartStyle) (string, error) {
	var output bytes.Buffer
	if err := t.WriteBarChart(&output, style); err != nil {
		return "", err
	}
	return output.String(), nil
}

// WriteBarChart writes the table as a vertical SVG bar chart.
func (t *Table) WriteBarChart(w io.Writer, style BarChartStyle) error {
	if t == nil {
		return fmt.Errorf("charts: cannot render a nil table")
	}
	if w == nil {
		return fmt.Errorf("charts: SVG output writer is nil")
	}
	if style.Width <= 0 || style.Height <= 0 {
		return fmt.Errorf("charts: SVG width and height must be positive")
	}
	if style.Margin < 0 || style.Margin*2 >= style.Height || style.Margin*2 >= style.Width {
		return fmt.Errorf("charts: SVG chart margin is invalid")
	}
	if style.LabelColumn < 0 || style.ValueColumn < 0 {
		return fmt.Errorf("charts: chart column indexes must not be negative")
	}

	values := make([]float64, t.RowCount())
	for row := range t.Rows {
		value, ok := t.Cell(row, style.ValueColumn)
		if !ok {
			return fmt.Errorf("charts: missing value in row %d, column %d", row, style.ValueColumn)
		}
		number, err := tableNumber(value)
		if err != nil {
			return fmt.Errorf("charts: value in row %d, column %d is not numeric: %w", row, style.ValueColumn, err)
		}
		values[row] = number
	}

	minimum := style.MinValue
	maximum := style.MaxValue
	if maximum <= minimum {
		minimum = 0
		maximum = 0
		for _, value := range values {
			if value < minimum {
				minimum = value
			}
			if value > maximum {
				maximum = value
			}
		}
		if maximum == minimum {
			maximum = minimum + 1
		}
	} else if style.MinValue > 0 {
		minimum = style.MinValue
	}

	plotLeft := style.Margin
	plotRight := style.Width - style.Margin
	plotTop := style.Margin
	plotBottom := style.Height - style.Margin

	if style.ShowLabels && style.LabelAngle != 0 {
		maxLabelLength := 0
		for row := range t.Rows {
			label, ok := t.Cell(row, style.LabelColumn)
			if ok && label != nil {
				if length := len([]rune(fmt.Sprint(label))); length > maxLabelLength {
					maxLabelLength = length
				}
			}
		}
		if maxLabelLength > 0 {
			radians := math.Abs(style.LabelAngle) * math.Pi / 180
			labelWidth := float64(maxLabelLength) * style.FontSize * 0.6
			horizontalReserve := labelWidth * math.Cos(radians)
			verticalReserve := labelWidth*math.Sin(radians) + style.FontSize
			plotRight -= horizontalReserve
			plotBottom -= verticalReserve
		}
	}
	plotWidth := plotRight - plotLeft
	plotHeight := plotBottom - plotTop

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.3f" height="%.3f" viewBox="0 0 %.3f %.3f">`+"\n",
		style.Width, style.Height, style.Width, style.Height)
	if style.Background != "" {
		fmt.Fprintf(&b, `  <rect x="0" y="0" width="%.3f" height="%.3f" fill="%s"/>`+"\n",
			style.Width, style.Height, escapeAttribute(style.Background))
	}

	titleY := style.FontSize
	if style.Title != "" {
		fmt.Fprintf(&b, `  <text x="%.3f" y="%.3f" fill="%s" font-family="sans-serif" font-size="%.3f" font-weight="bold" text-anchor="middle">%s</text>`+"\n",
			style.Width/2, titleY, escapeAttribute(style.LabelText), style.FontSize+2, escapeText(style.Title))
		plotTop += style.FontSize
		plotHeight = plotBottom - plotTop
	}

	if style.ShowGrid {
		for i := 0; i <= 5; i++ {
			ratio := float64(i) / 5
			y := plotBottom - ratio*plotHeight
			value := minimum + ratio*(maximum-minimum)
			fmt.Fprintf(&b, `  <line x1="%.3f" y1="%.3f" x2="%.3f" y2="%.3f" stroke="%s"/>`+"\n",
				plotLeft, y, plotRight, y, escapeAttribute(style.GridStroke))
			fmt.Fprintf(&b, `  <text x="%.3f" y="%.3f" fill="%s" font-family="sans-serif" font-size="%.3f" text-anchor="end" dominant-baseline="middle">%s</text>`+"\n",
				plotLeft-6, y, escapeAttribute(style.LabelText), style.FontSize, escapeText(formatChartNumber(value)))
		}
	}

	zeroY := chartY(0, minimum, maximum, plotTop, plotBottom)
	fmt.Fprintf(&b, `  <line x1="%.3f" y1="%.3f" x2="%.3f" y2="%.3f" stroke="%s"/>`+"\n",
		plotLeft, zeroY, plotRight, zeroY, escapeAttribute(style.LabelText))

	bars := len(values)
	if bars > 0 {
		slotWidth := plotWidth / float64(bars)
		barWidth := slotWidth - style.BarPadding
		if barWidth < 1 {
			barWidth = 1
		}

		for i, value := range values {
			y := chartY(value, minimum, maximum, plotTop, plotBottom)
			top := math.Min(y, zeroY)
			height := math.Abs(zeroY - y)
			x := plotLeft + float64(i)*slotWidth + style.BarPadding/2

			fmt.Fprintf(&b, `  <rect x="%.3f" y="%.3f" width="%.3f" height="%.3f" fill="%s"/>`+"\n",
				x, top, barWidth, height, escapeAttribute(style.BarFill))

			if style.ShowValues {
				valueY := top - 6
				if value < 0 {
					valueY = top + height + style.FontSize
				}
				fmt.Fprintf(&b, `  <text x="%.3f" y="%.3f" fill="%s" font-family="sans-serif" font-size="%.3f" text-anchor="middle">%s</text>`+"\n",
					x+barWidth/2, valueY, escapeAttribute(style.LabelText), style.FontSize, escapeText(formatChartNumber(value)))
			}

			if style.ShowLabels {
				interval := style.LabelInterval
				if interval < 1 {
					interval = 1
				}
				showLabel := i%interval == 0 || i == bars-1
				if showLabel {
					label, ok := t.Cell(i, style.LabelColumn)
					labelText := ""
					if ok && label != nil {
						labelText = fmt.Sprint(label)
					}
					labelX := x + barWidth/2
					labelY := plotBottom + style.FontSize + 6
					if style.LabelAngle == 0 {
						fmt.Fprintf(&b, `  <text x="%.3f" y="%.3f" fill="%s" font-family="sans-serif" font-size="%.3f" text-anchor="middle">%s</text>`+"\n",
							labelX, labelY, escapeAttribute(style.LabelText), style.FontSize, escapeText(labelText))
					} else {
						fmt.Fprintf(&b, `  <text x="%.3f" y="%.3f" fill="%s" font-family="sans-serif" font-size="%.3f" text-anchor="start" transform="rotate(%.3f %.3f %.3f)">%s</text>`+"\n",
							labelX, labelY, escapeAttribute(style.LabelText), style.FontSize, style.LabelAngle, labelX, labelY, escapeText(labelText))
					}
				}
			}
		}
	}

	b.WriteString("</svg>\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func tableNumber(value any) (float64, error) {
	switch number := value.(type) {
	case float64:
		return number, nil
	case float32:
		return float64(number), nil
	case int:
		return float64(number), nil
	case int8:
		return float64(number), nil
	case int16:
		return float64(number), nil
	case int32:
		return float64(number), nil
	case int64:
		return float64(number), nil
	case uint:
		return float64(number), nil
	case uint8:
		return float64(number), nil
	case uint16:
		return float64(number), nil
	case uint32:
		return float64(number), nil
	case uint64:
		return float64(number), nil
	default:
		return strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(value)), 64)
	}
}

func chartY(value, minimum, maximum, top, bottom float64) float64 {
	if maximum == minimum {
		return bottom
	}
	ratio := (value - minimum) / (maximum - minimum)
	return bottom - ratio*(bottom-top)
}

func formatChartNumber(value float64) string {
	text := strconv.FormatFloat(value, 'f', -1, 64)
	return text
}

func escapeText(value string) string {
	return strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	).Replace(value)
}

func escapeAttribute(value string) string {
	value = escapeText(value)
	return strings.ReplaceAll(value, `"`, "&quot;")
}
