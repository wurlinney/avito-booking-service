package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

type httpResult struct {
	Status int
	Body   map[string]any
}

func doPost(t *testing.T, url string, body any, token string) httpResult {
	t.Helper()
	b, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return doReq(t, req)
}

func doGet(t *testing.T, url, token string) httpResult {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return doReq(t, req)
}

func doReq(t *testing.T, req *http.Request) httpResult {
	t.Helper()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	var body map[string]any
	if len(data) > 0 {
		_ = json.Unmarshal(data, &body)
	}

	return httpResult{Status: resp.StatusCode, Body: body}
}

func (r httpResult) expect(t *testing.T, status int) httpResult {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status: got %d, want %d, body: %v", r.Status, status, r.Body)
	}
	return r
}

func findNextWeekday(target time.Weekday) time.Time {
	now := time.Now().UTC()
	daysUntil := (int(target) - int(now.Weekday()) + 7) % 7
	if daysUntil == 0 {
		daysUntil = 7
	}
	next := now.AddDate(0, 0, daysUntil)
	return time.Date(next.Year(), next.Month(), next.Day(), 0, 0, 0, 0, time.UTC)
}

func TestE2E_InfoEndpoint(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test")
	}
	ctx := t.Context()
	env, err := setupE2E(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	res := doGet(t, env.Server.URL+"/_info", "").expect(t, http.StatusOK)
	if res.Body["status"] != "ok" {
		t.Errorf("expected status ok, got %v", res.Body["status"])
	}
}

func TestE2E_AuthFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test")
	}
	ctx := t.Context()
	env, err := setupE2E(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	base := env.Server.URL

	doGet(t, base+"/rooms/list", "").expect(t, http.StatusUnauthorized)

	res := doPost(t, base+"/dummyLogin", map[string]string{"role": "admin"}, "").expect(t, http.StatusOK)
	adminToken, _ := res.Body["token"].(string)
	if adminToken == "" {
		t.Fatal("empty admin token")
	}

	res = doPost(t, base+"/dummyLogin", map[string]string{"role": "user"}, "").expect(t, http.StatusOK)
	userToken, _ := res.Body["token"].(string)
	if userToken == "" {
		t.Fatal("empty user token")
	}

	doGet(t, base+"/rooms/list", adminToken).expect(t, http.StatusOK)
	doPost(t, base+"/dummyLogin", map[string]string{"role": "superadmin"}, "").expect(t, http.StatusBadRequest)
	_ = userToken
}

func TestE2E_RegisterAndLogin(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test")
	}
	ctx := t.Context()
	env, err := setupE2E(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	base := env.Server.URL

	res := doPost(t, base+"/register", map[string]string{
		"email": "e2e@test.com", "password": "password123", "role": "user",
	}, "").expect(t, http.StatusCreated)
	u, _ := res.Body["user"].(map[string]any)
	if u["email"] != "e2e@test.com" {
		t.Errorf("email: got %v", u["email"])
	}

	res = doPost(t, base+"/login", map[string]string{
		"email": "e2e@test.com", "password": "password123",
	}, "").expect(t, http.StatusOK)
	token, _ := res.Body["token"].(string)
	if token == "" {
		t.Fatal("empty login token")
	}

	doPost(t, base+"/login", map[string]string{
		"email": "e2e@test.com", "password": "wrong",
	}, "").expect(t, http.StatusUnauthorized)

	doPost(t, base+"/register", map[string]string{
		"email": "e2e@test.com", "password": "password123", "role": "user",
	}, "").expect(t, http.StatusBadRequest)

	doPost(t, base+"/register", map[string]string{
		"email": "short@test.com", "password": "123", "role": "user",
	}, "").expect(t, http.StatusBadRequest)
}

func TestE2E_RoleAccess(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test")
	}
	ctx := t.Context()
	env, err := setupE2E(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	base := env.Server.URL

	adminToken := doPost(t, base+"/dummyLogin", map[string]string{"role": "admin"}, "").Body["token"].(string)
	userToken := doPost(t, base+"/dummyLogin", map[string]string{"role": "user"}, "").Body["token"].(string)

	doPost(t, base+"/rooms/create", map[string]string{"name": "Test"}, userToken).expect(t, http.StatusForbidden)
	doPost(t, base+"/bookings/create", map[string]any{"slotId": "00000000-0000-0000-0000-000000000000"}, adminToken).expect(t, http.StatusForbidden)
	doGet(t, base+"/bookings/my", adminToken).expect(t, http.StatusForbidden)
	doGet(t, base+"/bookings/list", userToken).expect(t, http.StatusForbidden)
}

func TestE2E_FullBookingFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test")
	}
	ctx := t.Context()
	env, err := setupE2E(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	base := env.Server.URL

	adminToken := doPost(t, base+"/dummyLogin", map[string]string{"role": "admin"}, "").Body["token"].(string)
	userToken := doPost(t, base+"/dummyLogin", map[string]string{"role": "user"}, "").Body["token"].(string)

	res := doPost(t, base+"/rooms/create", map[string]any{
		"name": "E2E Room", "description": "Test room", "capacity": 8,
	}, adminToken).expect(t, http.StatusCreated)
	roomData, _ := res.Body["room"].(map[string]any)
	roomID, _ := roomData["id"].(string)
	if roomID == "" {
		t.Fatal("empty room id")
	}

	nextMonday := findNextWeekday(time.Monday)
	doPost(t, base+fmt.Sprintf("/rooms/%s/schedule/create", roomID), map[string]any{
		"daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}, adminToken).expect(t, http.StatusCreated)

	doPost(t, base+fmt.Sprintf("/rooms/%s/schedule/create", roomID), map[string]any{
		"daysOfWeek": []int{1}, "startTime": "10:00", "endTime": "17:00",
	}, adminToken).expect(t, http.StatusConflict)

	res = doGet(t, base+"/rooms/list", userToken).expect(t, http.StatusOK)
	roomsList, _ := res.Body["rooms"].([]any)
	if len(roomsList) < 1 {
		t.Fatal("expected at least 1 room")
	}

	dateStr := nextMonday.Format("2006-01-02")
	res = doGet(t, base+fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, dateStr), userToken).expect(t, http.StatusOK)
	slotsList, _ := res.Body["slots"].([]any)
	if len(slotsList) != 18 {
		t.Fatalf("expected 18 slots, got %d", len(slotsList))
	}

	firstSlot, _ := slotsList[0].(map[string]any)
	slotID, _ := firstSlot["id"].(string)

	res = doPost(t, base+"/bookings/create", map[string]string{"slotId": slotID}, userToken).expect(t, http.StatusCreated)
	bookingData, _ := res.Body["booking"].(map[string]any)
	bookingID, _ := bookingData["id"].(string)
	if bookingData["status"] != "active" {
		t.Errorf("booking status: got %v", bookingData["status"])
	}

	doPost(t, base+"/bookings/create", map[string]string{"slotId": slotID}, userToken).expect(t, http.StatusConflict)

	res = doGet(t, base+fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, dateStr), userToken).expect(t, http.StatusOK)
	slotsList, _ = res.Body["slots"].([]any)
	if len(slotsList) != 17 {
		t.Errorf("expected 17 slots after booking, got %d", len(slotsList))
	}

	res = doGet(t, base+"/bookings/my", userToken).expect(t, http.StatusOK)
	myBookings, _ := res.Body["bookings"].([]any)
	if len(myBookings) != 1 {
		t.Fatalf("expected 1 booking, got %d", len(myBookings))
	}

	res = doGet(t, base+"/bookings/list?page=1&pageSize=10", adminToken).expect(t, http.StatusOK)
	allBookings, _ := res.Body["bookings"].([]any)
	if len(allBookings) < 1 {
		t.Error("expected at least 1 booking in admin list")
	}
	pagination, _ := res.Body["pagination"].(map[string]any)
	if pagination["total"].(float64) < 1 {
		t.Error("expected total >= 1")
	}

	res = doPost(t, base+fmt.Sprintf("/bookings/%s/cancel", bookingID), nil, userToken).expect(t, http.StatusOK)
	cancelData, _ := res.Body["booking"].(map[string]any)
	if cancelData["status"] != "cancelled" {
		t.Errorf("cancel status: got %v", cancelData["status"])
	}

	doPost(t, base+fmt.Sprintf("/bookings/%s/cancel", bookingID), nil, userToken).expect(t, http.StatusOK)

	res = doGet(t, base+fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, dateStr), userToken).expect(t, http.StatusOK)
	slotsList, _ = res.Body["slots"].([]any)
	if len(slotsList) != 18 {
		t.Errorf("expected 18 slots after cancel, got %d", len(slotsList))
	}

	doPost(t, base+"/bookings/create", map[string]string{"slotId": slotID}, userToken).expect(t, http.StatusCreated)
}

func TestE2E_InvalidRequests(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test")
	}
	ctx := t.Context()
	env, err := setupE2E(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	base := env.Server.URL

	adminToken := doPost(t, base+"/dummyLogin", map[string]string{"role": "admin"}, "").Body["token"].(string)
	userToken := doPost(t, base+"/dummyLogin", map[string]string{"role": "user"}, "").Body["token"].(string)

	doGet(t, base+"/rooms/not-a-uuid/slots/list?date=2026-04-06", adminToken).expect(t, http.StatusBadRequest)

	res := doPost(t, base+"/rooms/create", map[string]any{"name": "R"}, adminToken).expect(t, http.StatusCreated)
	roomData, _ := res.Body["room"].(map[string]any)
	roomID := roomData["id"].(string)

	doGet(t, base+fmt.Sprintf("/rooms/%s/slots/list?date=invalid", roomID), adminToken).expect(t, http.StatusBadRequest)
	doGet(t, base+fmt.Sprintf("/rooms/%s/slots/list", roomID), adminToken).expect(t, http.StatusBadRequest)
	doPost(t, base+"/bookings/create", map[string]string{"slotId": "bad-uuid"}, userToken).expect(t, http.StatusBadRequest)
	doPost(t, base+"/bookings/not-a-uuid/cancel", nil, userToken).expect(t, http.StatusBadRequest)
	doPost(t, base+"/rooms/create", nil, adminToken).expect(t, http.StatusBadRequest)
	doPost(t, base+"/register", "not json", "").expect(t, http.StatusBadRequest)
}
