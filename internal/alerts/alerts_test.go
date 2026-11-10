package alerts

import (
	"strings"
	"sync"
	"testing"
	"time"

	"sentinel-analytics/internal/models"
)

// Wednesday 2026-11-04: 10:00 is business hours, 22:00 is off hours.
var (
	workHour = time.Date(2026, 11, 4, 10, 0, 0, 0, time.UTC)
	nightHr  = time.Date(2026, 11, 4, 22, 0, 0, 0, time.UTC)
	saturday = time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)
)

func rulesByName(t *testing.T) map[string]Rule {
	t.Helper()
	m := map[string]Rule{}
	for _, r := range DefaultRules(5, 8, 18, 10) {
		m[r.Name] = r
	}
	for _, n := range []string{"brute_force", "off_hours_access", "invalid_user", "port_scan"} {
		if _, ok := m[n]; !ok {
			t.Fatalf("missing rule %q", n)
		}
	}
	return m
}

func failSSH(ip, user string, sev models.Severity) *models.SecurityEvent {
	return &models.SecurityEvent{
		Timestamp: workHour, IPOrigin: ip, Username: user,
		Result: models.ResultFail, EventType: models.EventTypeSSH, Severity: sev,
	}
}

func TestBruteForceFiresAtThreshold(t *testing.T) {
	rule := rulesByName(t)["brute_force"]
	ctx := NewRuleContext()
	for i := 1; i <= 4; i++ {
		if a := rule.Evaluate(failSSH("203.0.113.5", "root", models.SeverityMedium), ctx); a != nil {
			t.Fatalf("attempt %d: unexpected alert %q", i, a.Message)
		}
	}
	a := rule.Evaluate(failSSH("203.0.113.5", "root", models.SeverityMedium), ctx)
	if a == nil {
		t.Fatal("5th failure: expected brute_force alert")
	}
	if a.Count != 5 || a.SourceIP != "203.0.113.5" || a.Severity != models.SeverityCritical {
		t.Errorf("alert = %+v", a)
	}
}

func TestBruteForceCountsPerIPAndIgnoresOthers(t *testing.T) {
	rule := rulesByName(t)["brute_force"]
	ctx := NewRuleContext()
	for i := 0; i < 4; i++ {
		rule.Evaluate(failSSH("203.0.113.5", "root", models.SeverityMedium), ctx)
		rule.Evaluate(failSSH("203.0.113.6", "root", models.SeverityMedium), ctx)
	}
	// Successes and IP-less failures never count.
	ok := failSSH("203.0.113.5", "root", models.SeverityLow)
	ok.Result = models.ResultSuccess
	noIP := failSSH("", "root", models.SeverityMedium)
	for _, ev := range []*models.SecurityEvent{ok, noIP} {
		if a := rule.Evaluate(ev, ctx); a != nil {
			t.Fatalf("unexpected alert %q", a.Message)
		}
	}
	if got := ctx.RecentFailsByIP["203.0.113.5"]; got != 4 {
		t.Errorf("fails for .5 = %d, want 4", got)
	}
	if _, ok := ctx.RecentFailsByIP[""]; ok {
		t.Error("empty IP must not be tracked")
	}
}

func TestOffHoursAccess(t *testing.T) {
	rule := rulesByName(t)["off_hours_access"]
	cases := []struct {
		name string
		ts   time.Time
		res  models.EventResult
		want bool
	}{
		{"business hours", workHour, models.ResultSuccess, false},
		{"night", nightHr, models.ResultSuccess, true},
		{"weekend", saturday, models.ResultSuccess, true},
		{"start boundary 08:00", time.Date(2026, 11, 4, 8, 0, 0, 0, time.UTC), models.ResultSuccess, false},
		{"end boundary 18:00", time.Date(2026, 11, 4, 18, 0, 0, 0, time.UTC), models.ResultSuccess, true},
		{"failure at night", nightHr, models.ResultFail, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := &models.SecurityEvent{Timestamp: tc.ts, IPOrigin: "198.51.100.7", Username: "ana",
				Result: tc.res, EventType: models.EventTypeSSH}
			a := rule.Evaluate(ev, NewRuleContext())
			if (a != nil) != tc.want {
				t.Fatalf("alert = %v, want %v", a != nil, tc.want)
			}
		})
	}
}

func TestOffHoursMessage(t *testing.T) {
	rule := rulesByName(t)["off_hours_access"]

	ssh := &models.SecurityEvent{Timestamp: nightHr, IPOrigin: "198.51.100.7", Username: "ana",
		Result: models.ResultSuccess, EventType: models.EventTypeSSH}
	a := rule.Evaluate(ssh, NewRuleContext())
	if want := "Acceso fuera de horario: ana desde 198.51.100.7 a las 22:00"; a.Message != want {
		t.Errorf("ssh message = %q, want %q", a.Message, want)
	}

	sudo := &models.SecurityEvent{Timestamp: nightHr, Username: "ana",
		Result: models.ResultSuccess, EventType: models.EventTypeSudo}
	a = rule.Evaluate(sudo, NewRuleContext())
	if want := "Acceso fuera de horario: ana (sudo local) a las 22:00"; a.Message != want {
		t.Errorf("sudo message = %q, want %q", a.Message, want)
	}
	if strings.Contains(a.Message, "desde  ") || strings.HasPrefix(a.ID, "oh--") {
		t.Errorf("empty IP leaked into alert: %+v", a)
	}
}

func TestInvalidUser(t *testing.T) {
	rule := rulesByName(t)["invalid_user"]
	if a := rule.Evaluate(failSSH("203.0.113.9", "admin", models.SeverityHigh), NewRuleContext()); a == nil {
		t.Fatal("expected alert for high-severity failure")
	} else if a.Message != "Intento con usuario inexistente 'admin' desde 203.0.113.9" {
		t.Errorf("message = %q", a.Message)
	}
	if a := rule.Evaluate(failSSH("203.0.113.9", "admin", models.SeverityMedium), NewRuleContext()); a != nil {
		t.Errorf("medium failure must not alert: %q", a.Message)
	}
}

// --- Engine ---

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func newTestEngine(clock *fakeClock) (*Engine, *Subscriber) {
	e := NewEngine(DefaultRules(5, 8, 18, 10))
	e.now = clock.now
	sub := &Subscriber{ID: "test", Chan: make(chan *models.Alert, 64)}
	e.Subscribe(sub)
	return e, sub
}

func drain(sub *Subscriber) []*models.Alert {
	var out []*models.Alert
	for {
		select {
		case a := <-sub.Chan:
			out = append(out, a)
		default:
			return out
		}
	}
}

func TestEngineCooldownPerIP(t *testing.T) {
	clock := &fakeClock{t: workHour}
	e, sub := newTestEngine(clock)

	e.Evaluate(failSSH("203.0.113.9", "admin", models.SeverityHigh))
	e.Evaluate(failSSH("203.0.113.9", "admin", models.SeverityHigh))
	e.Evaluate(failSSH("203.0.113.10", "admin", models.SeverityHigh))
	if got := len(drain(sub)); got != 2 {
		t.Fatalf("alerts = %d, want 2 (one per IP)", got)
	}

	clock.t = clock.t.Add(5*time.Minute + time.Second)
	e.Evaluate(failSSH("203.0.113.9", "admin", models.SeverityHigh))
	if got := len(drain(sub)); got != 1 {
		t.Fatalf("after cooldown alerts = %d, want 1", got)
	}
}

func TestEngineCooldownPerUserForLocalEvents(t *testing.T) {
	clock := &fakeClock{t: nightHr}
	e, sub := newTestEngine(clock)
	sudo := func(user string) *models.SecurityEvent {
		return &models.SecurityEvent{Timestamp: nightHr, Username: user,
			Result: models.ResultSuccess, EventType: models.EventTypeSudo, Severity: models.SeverityMedium}
	}

	e.Evaluate(sudo("ana"))
	e.Evaluate(sudo("ana"))
	e.Evaluate(sudo("luis"))
	alerts := drain(sub)
	if len(alerts) != 2 {
		t.Fatalf("alerts = %d, want 2 (ana and luis; second ana in cooldown)", len(alerts))
	}
	if alerts[0].Username != "ana" || alerts[1].Username != "luis" {
		t.Errorf("users = %q, %q", alerts[0].Username, alerts[1].Username)
	}
}

func TestEngineResetCounters(t *testing.T) {
	e, sub := newTestEngine(&fakeClock{t: workHour})
	for i := 0; i < 4; i++ {
		e.Evaluate(failSSH("203.0.113.5", "root", models.SeverityMedium))
	}
	e.ResetCounters()
	for i := 0; i < 4; i++ {
		e.Evaluate(failSSH("203.0.113.5", "root", models.SeverityMedium))
	}
	for _, a := range drain(sub) {
		if a.RuleName == "brute_force" {
			t.Fatalf("brute_force fired after reset: %q", a.Message)
		}
	}
}

func TestEngineUnsubscribeAndSlowSubscriber(t *testing.T) {
	e := NewEngine(DefaultRules(5, 8, 18, 10))
	slow := &Subscriber{ID: "slow", Chan: make(chan *models.Alert)} // unbuffered, never read
	gone := &Subscriber{ID: "gone", Chan: make(chan *models.Alert, 1)}
	e.Subscribe(slow)
	e.Subscribe(gone)
	e.Unsubscribe("gone")
	if _, ok := <-gone.Chan; ok {
		t.Fatal("unsubscribed channel must be closed")
	}

	done := make(chan struct{})
	go func() {
		e.Evaluate(failSSH("203.0.113.9", "admin", models.SeverityHigh))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Evaluate blocked on a slow subscriber")
	}
}

// Run with -race: ResetCounters runs on a ticker goroutine in main.go.
func TestEngineConcurrentResetIsSafe(t *testing.T) {
	e := NewEngine(DefaultRules(5, 8, 18, 10))
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			e.Evaluate(failSSH("203.0.113.5", "root", models.SeverityMedium))
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			e.ResetCounters()
		}
	}()
	wg.Wait()
}

func blocked(ip string, port int) *models.SecurityEvent {
	return &models.SecurityEvent{Timestamp: workHour, IPOrigin: ip, Result: models.ResultBlocked,
		EventType: models.EventTypeFirewall, Severity: models.SeverityLow, DstPort: port, Protocol: "tcp"}
}

func TestPortScanFiresOnDistinctPorts(t *testing.T) {
	rule := rulesByName(t)["port_scan"]
	ctx := NewRuleContext()
	// Repeats of the same port do not count as a scan.
	for i := 0; i < 20; i++ {
		if a := rule.Evaluate(blocked("192.168.100.30", 22), ctx); a != nil {
			t.Fatalf("same port must not alert: %q", a.Message)
		}
	}
	var a *models.Alert
	for port := 1000; port < 1009; port++ { // 22 + 9 more = 10 distinct
		a = rule.Evaluate(blocked("192.168.100.30", port), ctx)
	}
	if a == nil {
		t.Fatal("10th distinct port: expected port_scan alert")
	}
	if a.Count != 10 || a.Severity != models.SeverityHigh || a.SourceIP != "192.168.100.30" {
		t.Errorf("alert = %+v", a)
	}
	if !strings.Contains(a.Message, "escaneo de puertos") {
		t.Errorf("message = %q", a.Message)
	}
}

func TestFirewallEventsDoNotTriggerLoginRules(t *testing.T) {
	e, sub := newTestEngine(&fakeClock{t: nightHr})
	for port := 1; port <= 9; port++ { // below the port_scan threshold
		ev := blocked("192.168.100.30", port)
		ev.Timestamp = nightHr
		e.Evaluate(ev)
	}
	if alerts := drain(sub); len(alerts) != 0 {
		t.Fatalf("firewall events raised %d login alerts: first %q", len(alerts), alerts[0].Message)
	}
}

func TestEngineResetClearsPortScanWindow(t *testing.T) {
	e, sub := newTestEngine(&fakeClock{t: workHour})
	for port := 1; port <= 9; port++ {
		e.Evaluate(blocked("192.168.100.30", port))
	}
	e.ResetCounters()
	e.Evaluate(blocked("192.168.100.30", 10))
	if alerts := drain(sub); len(alerts) != 0 {
		t.Fatalf("port_scan fired across the reset: %q", alerts[0].Message)
	}
}
