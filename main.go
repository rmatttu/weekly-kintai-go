// main.go
// 来週の月曜日から金曜日までの勤務予定（出社または在宅）を生成するコマンドラインツール
//
// 祝日ファイルの例
// {
//   "2025-09-15": "敬老の日",
//   "2025-09-23": "秋分の日"
// }
package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v2"
)

const version = "0.0.1"

// DisplayDay は、特定の日付の勤怠情報を保持する構造体です。
type DisplayDay struct {
	day                time.Time
	isHoliday          bool
	holidayName        string
	nameOfWeek         string
	workplaceSignature string
}

// toString は、日付と出社/在宅の文字列を生成します。例: "02/25 (火) 出社"
func (dd *DisplayDay) toString() string {
	if dd.isHoliday {
		return fmt.Sprintf("%s (%s) %s", dd.day.Format("01/02"), dd.nameOfWeek, dd.holidayName)
	}
	if dd.workplaceSignature == "h" {
		return fmt.Sprintf("%s (%s) 在宅", dd.day.Format("01/02"), dd.nameOfWeek)
	}
	if dd.workplaceSignature == "o" {
		return fmt.Sprintf("%s (%s) 出社", dd.day.Format("01/02"), dd.nameOfWeek)
	}
	return ""
}

// DayGenerator は、勤怠情報を生成するための構造体です。
type DayGenerator struct {
	holidays map[time.Time]string
}

// NewDayGenerator は、DayGeneratorを初期化するコンストラクタです。
func NewDayGenerator(holidays map[time.Time]string) *DayGenerator {
	return &DayGenerator{holidays: holidays}
}

// Generate は、指定された日付と勤務地シグネチャに基づいてDisplayDayを生成します。
func (dg *DayGenerator) Generate(target time.Time, workplaceSignature string) *DisplayDay {
	isHoliday := false
	holidayName := ""
	for holiday, name := range dg.holidays {
		if holiday.Year() == target.Year() && holiday.Month() == target.Month() && holiday.Day() == target.Day() {
			isHoliday = true
			holidayName = name
			break
		}
	}

	nameOfWeeks := []string{"日", "月", "火", "水", "木", "金", "土"}
	nameOfWeek := nameOfWeeks[target.Weekday()]

	return &DisplayDay{
		day:                target,
		isHoliday:          isHoliday,
		holidayName:        holidayName,
		nameOfWeek:         nameOfWeek,
		workplaceSignature: workplaceSignature,
	}
}

// getNextMonday は、指定された日付の次の月曜日を返します。
func getNextMonday(target time.Time) time.Time {
	daysUntilMonday := (7 - int(target.Weekday()) + 1) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	return target.AddDate(0, 0, daysUntilMonday)
}

// getMondayToFriday は、指定された月曜日から金曜日までの日付を返します。
func getMondayToFriday(monday time.Time) []time.Time {
	var dates []time.Time
	for i := 0; i < 5; i++ {
		dates = append(dates, monday.AddDate(0, 0, i))
	}
	return dates
}

// loadHolidays は、JSONファイルから祝日情報を読み込みます。
func loadHolidays(filename string) (map[time.Time]string, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("could not read file: %w", err)
	}

	var jsonLoad map[string]string
	if err := json.Unmarshal(data, &jsonLoad); err != nil {
		return nil, fmt.Errorf("could not unmarshal JSON: %w", err)
	}

	holidays := make(map[time.Time]string)
	for key, value := range jsonLoad {
		t, err := time.Parse("2006-01-02", key)
		if err != nil {
			return nil, fmt.Errorf("could not parse date %s: %w", key, err)
		}
		holidays[t] = value
	}
	return holidays, nil
}

func main() {
	app := &cli.App{
		Name:    "weekly-kintai",
		Usage:   "Generate weekly kintai mail template",
		Version: version,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "today",
				Aliases: []string{"t"},
				Usage:   "The target date (e.g., 2025-01-02)",
			},
			&cli.StringFlag{
				Name:    "holidays-json",
				Usage:   "Holidays JSON file",
				Value:   "date.json",
			},
		},
		ArgsUsage: "`(h|o){5}` h:Home, o:Office",
		Action: func(c *cli.Context) error {
			if c.NArg() != 1 {
				return cli.Exit("weekly_workplace_signature is required", 1)
			}
			weeklyWorkplaceSignature := c.Args().Get(0)
			if len(weeklyWorkplaceSignature) != 5 {
				return cli.Exit("weekly_workplace_signature must be 5 characters long", 1)
			}

			today := time.Now()
			if todayStr := c.String("today"); todayStr != "" {
				parsedDate, err := time.Parse("2006-01-02", todayStr)
				if err != nil {
					return cli.Exit(fmt.Sprintf("invalid date format: %s", todayStr), 1)
				}
				today = parsedDate
			}

			holidays, err := loadHolidays(c.String("holidays-json"))
			if err != nil {
				return cli.Exit(fmt.Sprintf("error loading holidays: %v", err), 1)
			}

			targetDate := today
			// 月曜日（=1）〜水曜日（=3）の場合、来週ではなく今週の月曜日を取得したいので
			// 日曜日（=0）として扱い、次の月曜日を計算する
			if today.Weekday() >= time.Monday && today.Weekday() <= time.Wednesday {
				targetDate = today.AddDate(0, 0, -int(today.Weekday()))
			}

			nextWeek := getMondayToFriday(getNextMonday(targetDate))
			dayGenerator := NewDayGenerator(holidays)

			var lines []string
			for i, day := range nextWeek {
				lines = append(lines, dayGenerator.Generate(day, string(weeklyWorkplaceSignature[i])).toString())
			}

			fmt.Println(strings.Join(lines, "\n"))
			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
