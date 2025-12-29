package doomsday

var dayOfWeekNames = [7]string{
	"Sunday",
	"Monday",
	"Tuesday",
	"Wednesday",
	"Thursday",
	"Friday",
	"Saturday",
}

func CalculateWeekday(year int, month int, day int) string {
	century := year / 100

	var centuryAnchor int
	switch century {
	case 16:
		centuryAnchor = 2
	case 17:
		centuryAnchor = 0
	case 18:
		centuryAnchor = 5
	case 19:
		centuryAnchor = 3
	case 20:
		centuryAnchor = 2
	default:
		c := century % 4
		centuryAnchors := [4]int{2, 0, 5, 3}
		centuryAnchor = centuryAnchors[c]
	}

	yearNum := year % 100

	doomsday := (centuryAnchor + yearNum + (yearNum / 4)) % 7

	leap := year%400 == 0 || (year%4 == 0 && year%100 != 0)

	var anchorDay int
	switch month {
	case 1:
		if leap {
			anchorDay = 4
		} else {
			anchorDay = 3
		}
	case 2:
		if leap {
			anchorDay = 29
		} else {
			anchorDay = 28
		}
	case 3:
		anchorDay = 14
	case 4:
		anchorDay = 4
	case 5:
		anchorDay = 9
	case 6:
		anchorDay = 6
	case 7:
		anchorDay = 11
	case 8:
		anchorDay = 8
	case 9:
		anchorDay = 5
	case 10:
		anchorDay = 10
	case 11:
		anchorDay = 7
	case 12:
		anchorDay = 12
	}

	delta := day - anchorDay

	weekday := (doomsday + delta) % 7

	if weekday < 0 {
		weekday += 7
	}

	return dayOfWeekNames[weekday]
}
