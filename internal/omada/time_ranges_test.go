package omada

import "testing"

func TestTimeRangeBodyMarksOnlyTheDaysWithPeriods(t *testing.T) {
	timeRange := TimeRange{Name: "office", Periods: []TimePeriod{{Day: 1, StartMinute: 8 * 60, EndMinute: 17*60 + 30}}}

	body := timeRangeBody(timeRange)

	entries := body["timeList"].([]timeEntry)
	if body["dayMon"] != true || body["dayTue"] != false || body["daySun"] != false || body["dayMode"] != customDayMode {
		t.Errorf("body = %v, want only Monday active in custom mode", body)
	}
	if len(entries) != 1 || entries[0].StartHour != 8 || entries[0].EndHour != 17 || entries[0].EndMinute != 30 {
		t.Errorf("entries = %+v, want 08:00 to 17:30 on Monday", entries)
	}
}

func TestTimeRangeSavedAsWeekdaysIsReadAsFiveDays(t *testing.T) {
	stored := storedTimeRange{Name: "weekdays", DayMode: 1, TimeList: []timeEntry{{DayType: weekdayType, StartHour: 9, EndHour: 17}}}

	timeRange := timeRangeFromStored(stored)

	if len(timeRange.Periods) != 5 || timeRange.Periods[0].Day != 1 || timeRange.Periods[4].Day != 5 {
		t.Errorf("periods = %+v, want Monday to Friday", timeRange.Periods)
	}
}

func TestTimeRangeSavedAsEveryDayAndWeekendExpandToTheirDays(t *testing.T) {
	everyDay := timeRangeFromStored(storedTimeRange{TimeList: []timeEntry{{DayType: everyDayType, EndHour: 1}}})
	weekend := timeRangeFromStored(storedTimeRange{TimeList: []timeEntry{{DayType: weekendType, EndHour: 1}}})

	if len(everyDay.Periods) != 7 || len(weekend.Periods) != 2 || weekend.Periods[0].Day != 6 {
		t.Errorf("every day = %d periods, weekend = %+v", len(everyDay.Periods), weekend.Periods)
	}
}
