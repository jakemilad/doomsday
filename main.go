package main

import (
	"doomsday-algo/doomsday"
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--benchmark" {
		benchmark()
		return
	}

	for {
		year := enterYear()
		month := enterMonth()
		day := enterDay()
		res := isValidDate(year, month, day)
		if !res {
			fmt.Print("Invalid date, try again")
			continue
		}
		weekday := doomsday.CalculateWeekday(year, month, day)
		fmt.Printf("Weekday for %04d-%02d-%02d is %s\n", year, month, day, weekday)
		break
	}
}

func isValidDate(year int, month int, day int) bool {
	const layout = "2006-01-02"
	dateString := fmt.Sprintf("%04d-%02d-%02d", year, month, day)
	_, err := time.Parse(layout, dateString)
	return err == nil
}

func enterYear() int {
	fmt.Print("Enter year (YYYY) 1600-2099: ")
	var year int
	fmt.Scanln(&year)
	if year < 1600 || year > 2099 {
		fmt.Println("Invalid year")
		return enterYear()
	}
	return year
}

func enterMonth() int {
	fmt.Print("Enter month (1-12): ")
	var month int
	fmt.Scanln(&month)
	if month < 1 || month > 12 {
		fmt.Println("Invalid month")
		return enterMonth()
	}
	return month
}

func enterDay() int {
	fmt.Print("Enter day (1-31): ")
	var day int
	fmt.Scanln(&day)
	if day < 1 || day > 31 {
		fmt.Println("Invalid day")
		return enterDay()
	}
	return day
}
