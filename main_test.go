package main

import "testing"

func TestDashboardEventRequiresFollowUpAfterCompletion(t *testing.T) {
	got, err := dashboardEvent(workOrder{ID: "WO-1042", Technician: "tech-17", DispatchStatus: "complete"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "follow-up required" {
		t.Fatalf("got %q, want follow-up required", got)
	}
}
