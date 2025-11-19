package deferred

import (
	"database/sql"
	"testing"
	"time"
)

const layout = "2006-01-02"

func TestCalculateDeferPayInDays1(t *testing.T) {
	current, _ := time.Parse(layout, "2023-11-11")
	cancel, _ := time.Parse(layout, "2024-01-20")
	deferDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	payInDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	res := CalculateDeferPayInDays(current, deferDays, payInDays, cancel)
	expect := 69
	if res != expect {
		t.Errorf("CalculateDeferPayInDays incorrect for test case 1, expect: %d, got %d", expect, res)
	}
}

func TestCalculateDeferPayInDays2(t *testing.T) {
	current, _ := time.Parse(layout, "2023-11-11")
	cancel, _ := time.Parse(layout, "2024-01-01")
	deferDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	payInDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	res := CalculateDeferPayInDays(current, deferDays, payInDays, cancel)
	expect := 50
	if res != expect {
		t.Errorf("CalculateDeferPayInDays incorrect for test case 1, expect: %d, got %d", expect, res)
	}
}

func TestCalculateDeferPayInDays3(t *testing.T) {
	current, _ := time.Parse(layout, "2023-11-11")
	cancel, _ := time.Parse(layout, "2023-11-13")
	deferDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	payInDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	res := CalculateDeferPayInDays(current, deferDays, payInDays, cancel)
	expect := 1
	if res != expect {
		t.Errorf("CalculateDeferPayInDays incorrect for test case 1, expect: %d, got %d", expect, res)
	}
}

func TestCalculateDeferPayInDays4(t *testing.T) {
	current, _ := time.Parse(layout, "2023-11-11")
	cancel, _ := time.Parse(layout, "2023-11-11")
	deferDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	payInDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	res := CalculateDeferPayInDays(current, deferDays, payInDays, cancel)
	expect := 0
	if res != expect {
		t.Errorf("CalculateDeferPayInDays incorrect for test case 1, expect: %d, got %d", expect, res)
	}
}

func TestCalculateDeferPayInDays5(t *testing.T) {
	current, _ := time.Parse(layout, "2023-11-11")
	cancel, _ := time.Parse(layout, "2023-01-01")
	deferDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	payInDays := sql.NullInt32{
		Int32: 1,
		Valid: true,
	}
	res := CalculateDeferPayInDays(current, deferDays, payInDays, cancel)
	expect := 0
	if res != expect {
		t.Errorf("CalculateDeferPayInDays incorrect for test case 1, expect: %d, got %d", expect, res)
	}
}
