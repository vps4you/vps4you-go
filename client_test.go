package vps4you

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var testToken = "v4y_live_" + strings.Repeat("d", 48)

func TestHTTPSEnforcementAndRedaction(t *testing.T) {
	if _, err := NewClient(testToken, WithBaseURL("http://example.com/api/v2")); err == nil {
		t.Fatal("expected error for non-localhost http:// URL")
	}
	if _, err := NewClient(testToken, WithBaseURL("https://user:pass@vps4you.hu/api/v2")); err == nil {
		t.Fatal("expected error for embedded credentials")
	}
	c, err := NewClient(testToken, WithBaseURL("http://127.0.0.1:8080/api/v2/"))
	if err != nil {
		t.Fatalf("unexpected error for localhost: %v", err)
	}
	if strings.Contains(c.String(), testToken) {
		t.Fatal("Client.String() leaked API token")
	}
	if c.BaseURL() != "http://127.0.0.1:8080/api/v2" {
		t.Fatalf("unexpected normalized baseURL: %s", c.BaseURL())
	}
}

func TestPathEncodingAndIdempotencyValidation(t *testing.T) {
	seg, err := EncodeSegment("bucket/a b", "bucket")
	if err != nil || seg != "bucket%2Fa%20b" {
		t.Fatalf("unexpected encoded segment: %q err=%v", seg, err)
	}
	for _, bad := range []string{"..", ".", "", "bad\nid"} {
		if _, err := EncodeSegment(bad, "x"); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
	if err := ValidateIdempotencyKey("valid-key-1234"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, bad := range []string{"short", "has space here", "bad\r\ninject"} {
		if err := ValidateIdempotencyKey(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestErrorParsingAndErrorsAs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", "req-go-99")
		w.Header().Set("Retry-After", "15")
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error":      map[string]any{"code": "rate_limit_exceeded", "message": "slow down", "details": map[string]any{"limit": 120}},
			"request_id": "req-go-99",
		})
	}))
	defer srv.Close()

	c, err := NewClient(testToken, WithBaseURL(srv.URL), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Account.Get(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if !apiErr.IsRateLimited() || apiErr.Code != "rate_limit_exceeded" || apiErr.RequestID != "req-go-99" || apiErr.RetryAfter != 15 {
		t.Fatalf("unexpected apiErr: %+v", apiErr)
	}
}

func TestRetryBehaviorAndRetryAfterCap(t *testing.T) {
	var calls atomic.Int32
	var slept []time.Duration
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			w.Header().Set("Retry-After", "999")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":"rl","message":"rl"}}`))
			return
		}
		if n == 2 && r.Method == http.MethodGet {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"code":"down","message":"down"}}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":[{"id":7}],"meta":{"page":1,"per_page":25,"total":1,"total_pages":1}}`))
	}))
	defer srv.Close()

	c, err := NewClient(testToken, WithBaseURL(srv.URL), WithMaxRetries(3), WithSleepFunc(func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		return nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	list, err := c.VPS.List(context.Background(), &ListOptions{PerPage: 25})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list.Data) != 1 || list.Data[0].ID != 7 {
		t.Fatalf("unexpected list: %+v", list)
	}
	if len(slept) != 2 || slept[0] != 60*time.Second {
		t.Fatalf("unexpected sleeps: %v", slept)
	}
}

func TestNoRetryPostWithoutKeyButRetryWithKey(t *testing.T) {
	var noKeyCalls atomic.Int32
	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		noKeyCalls.Add(1)
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":{"code":"gw","message":"gw"}}`))
	}))
	defer srv1.Close()

	c1, _ := NewClient(testToken, WithBaseURL(srv1.URL), WithMaxRetries(2), WithSleepFunc(func(context.Context, time.Duration) error { return nil }))
	if _, err := c1.VPS.Power(context.Background(), 5, "reboot", nil); err == nil {
		t.Fatal("expected error")
	}
	if noKeyCalls.Load() != 1 {
		t.Fatalf("expected 1 attempt without idempotency key, got %d", noKeyCalls.Load())
	}

	var keyCalls atomic.Int32
	var seenKey string
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenKey = r.Header.Get("Idempotency-Key")
		if keyCalls.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":{"code":"gw","message":"gw"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"action":{"id":"act-go","status":"queued","progress":0}}`))
	}))
	defer srv2.Close()

	c2, _ := NewClient(testToken, WithBaseURL(srv2.URL), WithMaxRetries(2), WithSleepFunc(func(context.Context, time.Duration) error { return nil }))
	resp, err := c2.VPS.Power(context.Background(), 5, "reboot", &RequestOptions{IdempotencyKey: "reboot-go-key-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if keyCalls.Load() != 2 || seenKey != "reboot-go-key-1" || resp.Action.ID != "act-go" {
		t.Fatalf("unexpected retry outcome calls=%d key=%q action=%+v", keyCalls.Load(), seenKey, resp.Action)
	}
}

func TestCrossOriginRedirectStripsAuthorization(t *testing.T) {
	var targetAuth string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"ok":true}}`))
	}))
	defer target.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/final", http.StatusFound)
	}))
	defer origin.Close()

	c, err := NewClient(testToken, WithBaseURL(origin.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Account.Get(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if targetAuth != "" {
		t.Fatalf("Authorization leaked across origin redirect: %q", targetAuth)
	}
}

func TestResponseSizeCapAndWaitHelpers(t *testing.T) {
	var polls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/health":
			if r.Header.Get("Authorization") != "" {
				t.Error("public /health should not send Authorization header")
			}
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		case r.URL.Path == "/actions/a1":
			st := "running"
			prog := 40
			if polls.Add(1) >= 2 {
				st = "completed"
				prog = 100
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "a1", "status": st, "progress": prog}})
		case r.URL.Path == "/account":
			_, _ = w.Write([]byte(`{"data":{"big":"` + strings.Repeat("x", 200) + `"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, _ := NewClient(testToken, WithBaseURL(srv.URL), WithMaxResponseBytes(64), WithSleepFunc(func(context.Context, time.Duration) error { return nil }))
	if _, err := c.Account.Get(context.Background()); err == nil {
		t.Fatal("expected response_too_large error")
	}

	c2, _ := NewClient(testToken, WithBaseURL(srv.URL), WithSleepFunc(func(context.Context, time.Duration) error { return nil }))
	if h, err := c2.Catalog.Health(context.Background()); err != nil || h["status"] != "ok" {
		t.Fatalf("unexpected health: %v %v", h, err)
	}
	act, err := c2.WaitForAction(context.Background(), "a1", &WaitOptions{PollInterval: time.Millisecond})
	if err != nil || act.Status != "completed" {
		t.Fatalf("unexpected action: %+v err=%v", act, err)
	}
}

func TestSecurityHardeningAndDNSRecordOmitEmpty(t *testing.T) {
	for _, bad := range []string{"../admin", "a/../b", "a/./b", "%2e%2e", "..%2fadmin", "a\\b", "a%00b"} {
		if _, err := EncodeSegment(bad, "seg"); err == nil {
			t.Fatalf("expected EncodeSegment to reject %q", bad)
		}
	}
	if _, err := EncodeSegment(nil, "seg"); err == nil {
		t.Fatal("expected EncodeSegment to reject nil")
	}

	b, err := json.Marshal(DNSRecord{Name: "www", Type: "A", Data: "1.2.3.4"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"ttl"`) {
		t.Fatalf("expected omitted TTL to be absent from JSON, got %s", string(b))
	}

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	var tokenCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tokens":
			tokenCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"code":"down","message":"echo ` + testToken + `","details":{"tok":"` + testToken + `"}}}`))
		case "/webhooks":
			http.Redirect(w, r, target.URL+"/steal", http.StatusTemporaryRedirect)
		case "/cred-redirect":
			w.Header().Set("Location", "https://u:p@example.com/x")
			w.WriteHeader(http.StatusFound)
		default:
			if r.Header.Get("Authorization") != "" {
				t.Errorf("expected no Authorization header on %s", r.URL.Path)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		}
	}))
	defer srv.Close()

	c, err := NewClient(testToken, WithBaseURL(srv.URL), WithMaxRetries(2), WithSleepFunc(func(context.Context, time.Duration) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	err = c.Do(context.Background(), http.MethodPost, "/tokens", nil, map[string]any{"name": "ci"}, nil, &RequestOptions{IdempotencyKey: "tok-go-key-1234"}, true)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || tokenCalls.Load() != 1 {
		t.Fatalf("expected 1 call and *APIError, got calls=%d err=%v", tokenCalls.Load(), err)
	}
	if strings.Contains(apiErr.Message, testToken) || strings.Contains(apiErr.Error(), testToken) {
		t.Fatalf("APIError leaked token: %+v", apiErr)
	}
	if _, err := c.Webhooks.Create(context.Background(), map[string]any{"name": "h"}); err == nil || !strings.Contains(err.Error(), "cross-origin") {
		t.Fatalf("expected cross-origin redirect rejection for POST, got %v", err)
	}
	if err := c.Do(context.Background(), http.MethodGet, "/cred-redirect", nil, nil, nil, nil, true); err == nil {
		t.Fatal("expected credential redirect rejection")
	}
	if err := c.Do(context.Background(), http.MethodGet, "/health", nil, nil, nil, &RequestOptions{Headers: map[string]string{"authorization": "Bearer leaked"}}, false); err != nil {
		t.Fatalf("unexpected health error: %v", err)
	}
	if err := c.Do(context.Background(), http.MethodGet, "/health", nil, nil, nil, &RequestOptions{Headers: map[string]string{"idempotency-key": "bad key"}}, false); err == nil {
		t.Fatal("expected invalid idempotency-key header rejection")
	}
}

func TestFloatingIPsAndVersion(t *testing.T) {
	if SDKVersion != "2.2.0" {
		t.Fatalf("expected SDKVersion 2.2.0, got %s", SDKVersion)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete && strings.HasSuffix(r.URL.Path, "/14") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"deleted":true,"id":14,"quarantined":true}`))
			return
		}
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/floating-ips" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":14,"ipv4":"203.0.113.10"}],"meta":{"total":1}}`))
			return
		}
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/assign") {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["target_service_id"] != float64(412346) {
				t.Errorf("expected target_service_id=412346, got %v", body["target_service_id"])
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"id":14,"ipv4":"203.0.113.10"},"unchanged":false}`))
	}))
	defer srv.Close()

	c, err := NewClient(testToken, WithBaseURL(srv.URL), WithAllowInsecureHTTP(true))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	ctx := context.Background()
	if _, err := c.FloatingIPs.List(ctx, nil); err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if _, err := c.FloatingIPs.Create(ctx, map[string]any{"label": "vip-1"}, &RequestOptions{IdempotencyKey: "go-fip-key-1"}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if _, err := c.FloatingIPs.Get(ctx, 14); err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if _, err := c.FloatingIPs.Update(ctx, 14, map[string]any{"label": "vip-2"}, nil); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if res, err := c.FloatingIPs.Assign(ctx, 14, map[string]any{"target_service_id": 412346}, nil); err != nil || res["unchanged"] != false {
		t.Fatalf("Assign failed: res=%v err=%v", res, err)
	}
	if _, err := c.FloatingIPs.Unassign(ctx, 14, nil, nil); err != nil {
		t.Fatalf("Unassign failed: %v", err)
	}
	if _, err := c.FloatingIPs.Renew(ctx, 14, map[string]any{"months": 2}, nil); err != nil {
		t.Fatalf("Renew failed: %v", err)
	}
	q, err := c.FloatingIPs.Delete(ctx, 14, nil)
	if err != nil || q["quarantined"] != true {
		t.Fatalf("expected quarantined delete map, got %v err=%v", q, err)
	}
	clean, err := c.FloatingIPs.Delete(ctx, 15, nil)
	if err != nil || clean != nil {
		t.Fatalf("expected nil on 204 delete, got %v err=%v", clean, err)
	}
}

func TestSnapshotsGoldenImagesAndNewV22Endpoints(t *testing.T) {
	if _, err := NewClient(testToken, WithUserAgent("bad\r\nagent")); err == nil {
		t.Fatal("expected control character rejection in User-Agent")
	}

	var invCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/invitations"):
			invCalls.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"code":"down","message":"down"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/vps/5/snapshots":
			if r.URL.Query().Get("dry_run") == "true" {
				_, _ = w.Write([]byte(`{"dry_run":true,"valid":true,"service_id":5}`))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"data":{"id":99,"snapshot_name":"usr-1","status":"creating"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/vps/5/snapshots/99/restore":
			_, _ = w.Write([]byte(`{"data":{"service_id":5,"snapshot_name":"usr-1","status":"rolled_back"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/golden-images":
			_, _ = w.Write([]byte(`{"data":{"id":7,"status":"queued"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/golden-images/7/deploy":
			_, _ = w.Write([]byte(`{"dry_run":true,"valid":true,"image_id":7}`))
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && (r.URL.Path == "/billing/auto-renewal" || r.URL.Path == "/billing/alerts" || r.URL.Path == "/organizations/1/invitations" || r.URL.Path == "/projects/3/resources"):
			_, _ = w.Write([]byte(`{"data":[],"meta":{"page":1,"per_page":25,"total":0,"total_pages":0}}`))
		case r.URL.Path == "/non-local-redir":
			http.Redirect(w, r, "http://evil.example.com/x", http.StatusFound)
		default:
			_, _ = w.Write([]byte(`{"data":{"ok":true}}`))
		}
	}))
	defer srv.Close()

	c, err := NewClient(testToken, WithBaseURL(srv.URL), WithMaxRetries(2), WithSleepFunc(func(context.Context, time.Duration) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if err := c.Do(ctx, http.MethodGet, "/non-local-redir", nil, nil, nil, nil, true); err == nil {
		t.Fatal("expected non-localhost http redirect rejection when allowInsecureHTTP=false")
	}

	snapDry, err := c.Snapshots.Create(ctx, 5, map[string]any{"label": "pre"}, &RequestOptions{DryRun: true})
	if err != nil || snapDry["dry_run"] != true {
		t.Fatalf("unexpected snapshot dry_run: %v %v", snapDry, err)
	}
	snap, err := c.Snapshots.Create(ctx, 5, map[string]any{"label": "pre"}, nil)
	if err != nil || snap["data"] == nil {
		t.Fatalf("unexpected snapshot create: %v %v", snap, err)
	}
	rest, err := c.Snapshots.Restore(ctx, 5, 99, nil)
	if err != nil || rest["data"] == nil {
		t.Fatalf("unexpected snapshot restore: %v %v", rest, err)
	}
	gi, err := c.GoldenImages.Create(ctx, map[string]any{"source_service_id": 5}, nil)
	if err != nil || gi["data"] == nil {
		t.Fatalf("unexpected golden image create: %v %v", gi, err)
	}
	dep, err := c.GoldenImages.Deploy(ctx, 7, map[string]any{"target_service_id": 5}, &RequestOptions{DryRun: true})
	if err != nil || dep["dry_run"] != true {
		t.Fatalf("unexpected golden image deploy: %v %v", dep, err)
	}

	if _, err := c.Organizations.UpdateMember(ctx, 1, 2, map[string]any{"role": "admin"}, nil); err != nil {
		t.Fatalf("UpdateMember failed: %v", err)
	}
	pending := true
	if _, err := c.Organizations.ListInvitations(ctx, 1, &pending, nil); err != nil {
		t.Fatalf("ListInvitations failed: %v", err)
	}
	if _, err := c.Organizations.CreateInvitation(ctx, 1, map[string]any{"email": "a@example.com"}); err == nil {
		t.Fatal("expected error from failing CreateInvitation")
	}
	if err := c.Do(ctx, http.MethodPost, "/orgs/1/invitations", nil, map[string]any{"email": "b@example.com"}, nil, &RequestOptions{IdempotencyKey: "inv-go-key-1234"}, true); err == nil {
		t.Fatal("expected error from /orgs invitations")
	}
	if invCalls.Load() != 2 {
		t.Fatalf("expected 2 total invitation POST attempts (no retry), got %d", invCalls.Load())
	}
	if err := c.Organizations.DeleteInvitation(ctx, 1, 9, nil); err != nil {
		t.Fatalf("DeleteInvitation failed: %v", err)
	}
	if _, err := c.Billing.GetProtection(ctx); err != nil {
		t.Fatalf("GetProtection failed: %v", err)
	}
	if _, err := c.Billing.UpdateProtection(ctx, map[string]any{"notify_email": true}, nil); err != nil {
		t.Fatalf("UpdateProtection failed: %v", err)
	}
	if _, err := c.Billing.ListAutoRenewal(ctx, nil); err != nil {
		t.Fatalf("ListAutoRenewal failed: %v", err)
	}
	if _, err := c.Billing.SetAutoRenewal(ctx, 42, map[string]any{"enabled": true}, nil); err != nil {
		t.Fatalf("SetAutoRenewal failed: %v", err)
	}
	if _, err := c.Billing.DeleteAutoRenewal(ctx, 42, nil); err != nil {
		t.Fatalf("DeleteAutoRenewal failed: %v", err)
	}
	if _, err := c.Billing.ListAlerts(ctx, nil); err != nil {
		t.Fatalf("ListAlerts failed: %v", err)
	}
	if _, err := c.Projects.ListResources(ctx, 3, nil); err != nil {
		t.Fatalf("ListResources failed: %v", err)
	}
	if _, err := c.Projects.AssignResource(ctx, 3, map[string]any{"service_id": 42}, nil); err != nil {
		t.Fatalf("AssignResource failed: %v", err)
	}
	if err := c.Projects.RemoveResource(ctx, 3, 42, nil); err != nil {
		t.Fatalf("RemoveResource failed: %v", err)
	}
}
