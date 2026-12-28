package model

import (
	"math"
	"testing"
)

func TestDeriveConditionFields(t *testing.T) {
	raw := `{"soc":80,"lfTyrePressure":270.481,"rfTyrePressure":267.735,` +
		`"lrTyrePressure":271.854,"rrTyrePressure":273.227,` +
		`"leaveMaintainDay":12,"maintainMileageRemaind":3400}`
	bar, days, km := DeriveConditionFields(raw)
	if math.Abs(bar-2.71) > 1e-9 {
		t.Fatalf("tirePressureBar = %v, want 2.71", bar)
	}
	if days != 12 || km != 3400 {
		t.Fatalf("maintenance = %d 天 / %d km, want 12 / 3400", days, km)
	}
}

func TestDeriveConditionFieldsMissingOrZero(t *testing.T) {
	for name, raw := range map[string]string{
		"empty":            ``,
		"not json":         `not json`,
		"fields missing":   `{"soc":80}`,
		"zeros from tbox":  `{"lfTyrePressure":0,"rfTyrePressure":0,"leaveMaintainDay":0,"maintainMileageRemaind":0}`,
		"null tyre fields": `{"lfTyrePressure":null,"leaveMaintainDay":null}`,
	} {
		bar, days, km := DeriveConditionFields(raw)
		if bar != 0 || days != 0 || km != 0 {
			t.Fatalf("%s: got %v / %d / %d, want all zero", name, bar, days, km)
		}
	}
}

func TestDeriveConditionFieldsStringNumbers(t *testing.T) {
	raw := `{"lfTyrePressure":"250","rfTyrePressure":"250","leaveMaintainDay":"7","maintainMileageRemaind":"900"}`
	bar, days, km := DeriveConditionFields(raw)
	if bar != 2.5 || days != 7 || km != 900 {
		t.Fatalf("got %v / %d / %d, want 2.5 / 7 / 900", bar, days, km)
	}
}

func TestFillDerivedFromRaw(t *testing.T) {
	input := IngestConditionInput{RawJSON: `{"lfTyrePressure":300,"rfTyrePressure":300,"lrTyrePressure":300,"rrTyrePressure":300}`}
	input.FillDerived()
	if input.TirePressureBar != 3 {
		t.Fatalf("TirePressureBar = %v, want 3", input.TirePressureBar)
	}
}
