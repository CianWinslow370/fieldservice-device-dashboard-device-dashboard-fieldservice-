package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

type workOrder struct{ ID, PhotoURL, Technician, DispatchStatus, FollowUp string }

func dashboardEvent(order workOrder) (string, error) {
	if order.ID == "" || order.Technician == "" {
		return "", fmt.Errorf("work order needs an id and technician")
	}
	if order.DispatchStatus == "complete" && order.FollowUp == "" {
		return "follow-up required", nil
	}
	return order.DispatchStatus, nil
}

func main() {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		log.Fatal("INFRAI_API_KEY is required")
	}
	baseURL := os.Getenv("INFRAI_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.infrai.cc"
	}
	client := NewClient(baseURL, key)
	ctx := context.Background()
	if err := client.CreateChannel(ctx, "fieldservice-device-status"); err != nil {
		log.Fatal(err)
	}
	order := workOrder{ID: "WO-1042", PhotoURL: "https://example.invalid/photos/WO-1042.jpg", Technician: "tech-17", DispatchStatus: "complete", FollowUp: ""}
	state, err := dashboardEvent(order)
	if err != nil {
		log.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]any{"work_order": order, "state": state})
	if err := client.PublishStatus(ctx, statusEvent{Channel: "fieldservice-device-status", Event: "device.status", Data: string(payload), AccountID: "field-ops"}); err != nil {
		log.Fatal(err)
	}
	var metrics json.RawMessage
	if err := client.QueryMetrics(ctx, &metrics); err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	log.Println("dashboard stream published; metrics queried")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
