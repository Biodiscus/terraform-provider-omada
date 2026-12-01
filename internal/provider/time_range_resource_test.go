package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

func TestTimeRangeSurvivesAModelRoundTrip(t *testing.T) {
	var diagnostics diag.Diagnostics
	original := omada.TimeRange{
		ID: "t1", Name: "office hours",
		Periods: []omada.TimePeriod{{Day: 1, StartMinute: 8 * 60, EndMinute: 18*60 + 30}, {Day: 7, StartMinute: 0, EndMinute: 60}},
	}

	result := timeRangeFromModel(t.Context(), modelFromTimeRange(original, &diagnostics), &diagnostics)

	if diagnostics.HasError() || len(result.Periods) != 2 {
		t.Fatalf("result = %+v, diagnostics = %v", result, diagnostics)
	}
	for _, period := range original.Periods {
		if !containsPeriod(result.Periods, period) {
			t.Errorf("result = %+v, want it to contain %+v", result.Periods, period)
		}
	}
}

func containsPeriod(periods []omada.TimePeriod, wanted omada.TimePeriod) bool {
	for _, period := range periods {
		if period == wanted {
			return true
		}
	}
	return false
}

func TestMinuteOfDayReadsHoursAndMinutes(t *testing.T) {
	var diagnostics diag.Diagnostics

	minute := minuteOfDay("18:30", &diagnostics)

	if minute != 18*60+30 || diagnostics.HasError() {
		t.Errorf("minute = %d, diagnostics = %v, want 1110", minute, diagnostics)
	}
}

func TestMinuteOfDayRejectsFormatsThatWouldNotReadBackTheSame(t *testing.T) {
	for _, clock := range []string{"8:00", "08:0", "25:00", "noon", "24:00"} {
		var diagnostics diag.Diagnostics

		minuteOfDay(clock, &diagnostics)

		if !diagnostics.HasError() {
			t.Errorf("%q: want an error", clock)
		}
	}
}

func TestPeriodThatEndsBeforeItStartsIsRejected(t *testing.T) {
	var diagnostics diag.Diagnostics
	period := periodModel{Day: types.StringValue("monday"), Start: types.StringValue("18:00"), End: types.StringValue("09:00")}

	periodFromModel(period, &diagnostics)

	if !diagnostics.HasError() {
		t.Error("want an error for a period that ends before it starts")
	}
}

func TestUnknownDayIsRejected(t *testing.T) {
	var diagnostics diag.Diagnostics

	dayNumber("funday", &diagnostics)

	if !diagnostics.HasError() {
		t.Error("want an error for an unknown day")
	}
}

func TestMondayIsDayOneAndSundayIsDaySeven(t *testing.T) {
	var diagnostics diag.Diagnostics

	monday := dayNumber("monday", &diagnostics)
	sunday := dayNumber("sunday", &diagnostics)

	if monday != 1 || sunday != 7 || diagnostics.HasError() {
		t.Errorf("monday = %d, sunday = %d, diagnostics = %v", monday, sunday, diagnostics)
	}
}
