package omada

import (
	"context"
	"fmt"
	"net/http"
)

const (
	timeRangesPath = "setting/profiles/timeranges"

	customDayMode = 3

	everyDayType = 0
	weekdayType  = -1
	weekendType  = -2

	minutesPerHour = 60
)

// dayFlagNames are the controller's per-day switches, from Monday (day 1) to Sunday (day 7).
var dayFlagNames = [...]string{"dayMon", "dayTue", "dayWed", "dayThu", "dayFri", "daySat", "daySun"}

// TimeRange is a schedule. Day 1 is Monday and day 7 is Sunday.
type TimeRange struct {
	ID      string
	Name    string
	Periods []TimePeriod
}

type TimePeriod struct {
	Day         int64
	StartMinute int64
	EndMinute   int64
}

type timeEntry struct {
	DayType     int64 `json:"dayType"`
	StartHour   int64 `json:"startTimeH"`
	StartMinute int64 `json:"startTimeM"`
	EndHour     int64 `json:"endTimeH"`
	EndMinute   int64 `json:"endTimeM"`
}

type storedTimeRange struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	DayMode  int64       `json:"dayMode"`
	TimeList []timeEntry `json:"timeList"`
}

type createdTimeRange struct {
	ID string `json:"profileId"`
}

func (client *Client) CreateTimeRange(ctx context.Context, timeRange TimeRange) (string, error) {
	var created createdTimeRange
	if err := client.send(ctx, http.MethodPost, client.siteURL(timeRangesPath), timeRangeBody(timeRange), &created); err != nil {
		return "", fmt.Errorf("create time range %q: %w", timeRange.Name, err)
	}
	return created.ID, nil
}

func (client *Client) GetTimeRange(ctx context.Context, id string) (TimeRange, error) {
	current, err := client.findObject(ctx, client.siteURL(timeRangesPath), "id", id)
	if err != nil {
		return TimeRange{}, fmt.Errorf("read time range: %w", err)
	}
	var stored storedTimeRange
	if err := decodeObject(current, &stored); err != nil {
		return TimeRange{}, err
	}
	return timeRangeFromStored(stored), nil
}

func (client *Client) UpdateTimeRange(ctx context.Context, id string, timeRange TimeRange) error {
	current, err := client.findObject(ctx, client.siteURL(timeRangesPath), "id", id)
	if err != nil {
		return fmt.Errorf("read time range before update: %w", err)
	}
	body, err := overlay(current, timeRangeBody(timeRange))
	if err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPatch, client.siteURL(timeRangesPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update time range %q: %w", timeRange.Name, err)
	}
	return nil
}

func (client *Client) DeleteTimeRange(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(timeRangesPath+"/"+id)); err != nil {
		return fmt.Errorf("delete time range: %w", err)
	}
	return nil
}

// timeRangeBody always uses the custom mode, which can describe every schedule the other modes can.
func timeRangeBody(timeRange TimeRange) object {
	body := object{"name": timeRange.Name, "dayMode": customDayMode}
	for _, flagName := range dayFlagNames {
		body[flagName] = false
	}

	entries := []timeEntry{}
	for _, period := range timeRange.Periods {
		body[dayFlagNames[period.Day-1]] = true
		entries = append(entries, timeEntry{
			DayType:     period.Day,
			StartHour:   period.StartMinute / minutesPerHour,
			StartMinute: period.StartMinute % minutesPerHour,
			EndHour:     period.EndMinute / minutesPerHour,
			EndMinute:   period.EndMinute % minutesPerHour,
		})
	}
	body["timeList"] = entries
	return body
}

func timeRangeFromStored(stored storedTimeRange) TimeRange {
	timeRange := TimeRange{ID: stored.ID, Name: stored.Name}
	for _, entry := range stored.TimeList {
		startMinute := entry.StartHour*minutesPerHour + entry.StartMinute
		endMinute := entry.EndHour*minutesPerHour + entry.EndMinute
		for _, day := range daysOfEntry(entry.DayType) {
			timeRange.Periods = append(timeRange.Periods, TimePeriod{Day: day, StartMinute: startMinute, EndMinute: endMinute})
		}
	}
	return timeRange
}

// daysOfEntry expands the shortcuts the controller offers for every day, weekdays and the weekend.
func daysOfEntry(dayType int64) []int64 {
	switch dayType {
	case everyDayType:
		return []int64{1, 2, 3, 4, 5, 6, 7}
	case weekdayType:
		return []int64{1, 2, 3, 4, 5}
	case weekendType:
		return []int64{6, 7}
	}
	return []int64{dayType}
}
