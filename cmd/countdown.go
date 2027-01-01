/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	l "barbtils/internal/logger"
	"fmt"
	"os"
	"strconv"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
)

var countdownCmd = &cobra.Command{
	Use:     "countdown",
	Aliases: []string{"cd"},
	Short:   "Create Countdowns",
	Run: func(cmd *cobra.Command, args []string) {
		err := cmd.ParseFlags(args)
		if err != nil {
			l.Logger.Error("[COUNTDOWN]", "Error in parsing Flags", err)
		}
		inputTitle := cmd.Flag("create").Value.String()
		l.Logger.Debug("[COUNTDOWN]", "User Input Title", inputTitle)

		inputDuration := cmd.Flag("duration").Value.String()
		l.Logger.Debug("[COUNTDOWN]", "User Input Duration", inputDuration)

		parsedDuration, err := time.ParseDuration(inputDuration)
		if err != nil {
			l.Logger.Error("[COUNTDOWN]", "Error in parsing Duration", err)
		} else {
			createAndStartCountdown(parsedDuration, inputTitle)
		}
	},
}

var getCountdownsCmd = &cobra.Command{
	Use:   "get",
	Short: "Get Countdowns",
	Run: func(cmd *cobra.Command, args []string) {
		if jsonEnabled {
			if err := emitJSON(queryRunningCountdownJSON()); err != nil {
				l.Logger.Fatal("Error while writing JSON output", "Error", err)
			}
		} else {
			queryRunningCountdown()
		}
	},
}

func initState() {
	path := DefaultStatePath
	err := os.MkdirAll(path, 0755)
	if err != nil {
		l.Logger.Error("[COUNTDOWN]", "Error creating State directory:", err)
	}

}

func init() {
	RootCmd.AddCommand(countdownCmd)
	countdownCmd.AddCommand(getCountdownsCmd)

	initState()

	// countdownCmd.Flags().BoolP("start", "s", false, "Start Countdown")
	countdownCmd.Flags().StringP("create", "c", "", "Create a countdown title/name")

	countdownCmd.Flags().StringP("duration", "t", "", "Parse the Countdown's Duration")
}

func createAndStartCountdown(t time.Duration, title string) {
	l.Logger.Debug("[COUNTDOWN]", "Parsed Time in Minutes", t.Minutes())

	now := time.Now()
	endTime := strconv.FormatInt(now.Add(t).Unix(), 10)
	l.Logger.Debug("[COUNTDOWN]", "End time", endTime)

	fileNameAndPath := DefaultStatePath + "/" + endTime
	l.Logger.Debug("[COUNTDOWN]", "File Path", fileNameAndPath)

	if err := os.WriteFile(fileNameAndPath, []byte(title), 0755); err != nil {
		l.Logger.Fatal(err)
	}
}

type countdownJSON struct {
	ID         int       `json:"id"`
	Name       string    `json:"name"`
	HasElapsed bool      `json:"elapsed"`
	EndTime    time.Time `json:"end_time"`
	Result     bstResult `json:"result"`
}

func queryRunningCountdownJSON() []countdownJSON {

	entries, err := queryRunningCountdownFiles()
	if err != nil {
		l.Logger.Error("[COUNTDOWN]", "err", err)
	}

	// var data map[int]string = make(map[int]string)
	var res []countdownJSON
	for i, v := range entries {
		l.Logger.Debugf("strconv.Itoa(i): %v\n", strconv.Itoa(i))
		l.Logger.Debugf("v: %v\n", v)

		textToTime, err := strconv.Atoi(v.Name())
		if err != nil {
			l.Logger.Error("[COUNTDOWN]", "err", err)
		}

		endTime := time.Unix(int64(textToTime), int64(0))

		countdownTitle, err := os.ReadFile(DefaultStatePath + "/" + v.Name())
		if err != nil {
			l.Logger.Fatal("[COUNTDOWN]", "Error Reading Data", err)
		}

		totalSec := time.Until(endTime).Seconds()
		d := int64(totalSec) / 86400
		remainder := int64(totalSec) % 86400
		h := remainder / 3600
		remainder %= 3600
		m := remainder / 60
		s := remainder % 60

		res = append(res, countdownJSON{
			ID:         i,
			Name:       string(countdownTitle),
			HasElapsed: !endTime.After(time.Now()),
			EndTime:    endTime,
			Result: bstResult{
				TotalSeconds: int64(totalSec),
				Formatted:    fmt.Sprintf("%dd %dh %dm %ds", d, h, m, s),
				Breakdown:    bstBreakdown{Days: d, Hours: h, Minutes: m, Seconds: s},
				AsDays:       float64(totalSec) / 86400.0,
				AsHours:      float64(totalSec) / 3600.0,
				AsMinutes:    float64(totalSec) / 60.0,
			},
		})
	}

	// 	for i, v := range data {
	//
	// 		time.Parse(time.Now().Format())
	// 		res = append(res, countdownJSON{
	// 			ID: i,
	// 			Name: v,
	// 			HasElapsed: ,
	// 		})
	// 	}

	//
	return res
}

func queryRunningCountdownFiles() ([]os.DirEntry, error) {
	files, err := os.ReadDir(DefaultStatePath)
	if err != nil {
		return nil, err
	}

	l.Logger.Debugf("files: %v\n", files)

	return files, nil
}

func queryRunningCountdown() {
	lipgloss.Println(renderCountdownTable(queryRunningCountdownJSON(), time.Now()))
}

// renderCountdownTable lists countdowns with the time each has left.
func renderCountdownTable(rows []countdownJSON, now time.Time) string {
	if len(rows) == 0 {
		return tasksMuted.Render("  (no countdowns)")
	}
	cells := make([][]string, 0, len(rows))
	for _, r := range rows {
		status, left := tasksAccent.Render("running"), tasksAccent.Render(fmtShort(r.EndTime.Sub(now)))
		if !r.EndTime.After(now) {
			status, left = tasksDim.Render("elapsed"), tasksMuted.Render("—")
		}
		cells = append(cells, []string{
			fmt.Sprintf("%d", r.ID),
			r.Name,
			status,
			left,
			r.EndTime.Local().Format("Mon 02 Jan " + clockFmt),
		})
	}
	return renderColumns(
		[]string{"#", "TITLE/DESCRIPTION", "STATUS", "LEFT", "ENDS"},
		cells,
		[]bool{true, false, false, false, false},
	)
}
