package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/alexeyco/simpletable"
)

// colors
var (
	reset  = "\033[0m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	// blue      = "\033[34m"
	// purple    = "\033[35m"
	// cyan      = "\033[36m"
	// gray      = "\033[37m"
	// dark_gray = "\x1b[38;5;236m"
	// white     = "\033[97m"
)

// gives color to output and prints the results
// take a slice of stream prints to output and
// returns an error or nil if no errors
func pPrint(s []stream) error {
	if len(s) == 0 {
		return errors.New("input slice is empty or no live streams currently")
	}

	table := simpletable.New()

	table.Header = &simpletable.Header{
		Cells: []*simpletable.Cell{
			{Align: simpletable.AlignLeft, Text: "#"},
			{Align: simpletable.AlignLeft, Text: "Streamer"},
			{Align: simpletable.AlignLeft, Text: "Live?"},
			{Align: simpletable.AlignLeft, Text: "URL"},
		},
	}

	for i, n := range s {
		switch n.live {
		case true:
			r := []*simpletable.Cell{
				{Align: simpletable.AlignLeft, Text: fmt.Sprintf("%d", i)},
				{Text: n.name},
				{Align: simpletable.AlignLeft, Text: fmt.Sprintf("%sLive!%s", green, reset)},
				{Text: n.url},
			}
			table.Body.Cells = append(table.Body.Cells, r)
		case false:
			r := []*simpletable.Cell{
				{Align: simpletable.AlignLeft, Text: fmt.Sprintf("%d", i)},
				{Text: n.name},
				{Align: simpletable.AlignLeft, Text: fmt.Sprintf("%sOffline%s", red, reset)},
				{Text: n.url},
			}
			table.Body.Cells = append(table.Body.Cells, r)
		default:
			return errors.New("unexpected error on reading the bool from stream struct")
		}
	}

	table.SetStyle(simpletable.StyleCompactLite)
	fmt.Println(table.String())

	return nil
}

func csvPrint(s []stream) error {
	o := csv.NewWriter(os.Stdout)
	defer o.Flush()

	if err := o.Write([]string{"streamer", "live", "url"}); err != nil {
		return err
	}

	for _, s := range s {
		record := []string{
			s.name,
			strconv.FormatBool(s.live),
			s.url,
		}
		if err := o.Write(record); err != nil {
			return err
		}
	}

	return o.Error()
}
