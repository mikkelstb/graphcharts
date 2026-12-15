package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	charts "github.com/mikkelstb/graphcharts"
)

func main() {

	nt := charts.NewTable("Date", "Articles")
	myDate := time.Now().AddDate(0, 0, -31)

	for range 31 {
		nt.AddRow(myDate.Format("2006-01-02"), rand.IntN(200)+1)
		myDate = myDate.AddDate(0, 0, 1)
	}

	outfile, err := os.Create("test.svg")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer outfile.Close()

	style := charts.DefaultBarChartStyle()
	style.Height = 700
	style.Background = "#f8fafc"
	style.Title = "Articles"
	style.LabelInterval = 1
	style.LabelAngle = 45

	err = nt.WriteSVG(outfile, style)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
