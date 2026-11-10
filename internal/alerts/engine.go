package alerts

import (
	"log"
	"sync"
	"time"

	"sentinel-analytics/internal/models"
)

// Subscriber receives alerts via a channel (used by WebSocket connections).
type Subscriber struct {
	ID   string
	Chan chan *models.Alert
}

// Engine evaluates incoming events against alert rules and pushes matches
// to all active WebSocket subscribers. This replaces the 30-second polling
// approach (dcc.Interval) from the Python plan with sub-second push.
type Engine struct {
	rules       []Rule
	ctx         *RuleContext
	subscribers map[string]*Subscriber
	mu          sync.RWMutex
	cooldowns   map[string]time.Time // ruleName+key -> last alert time
	// evalMu serializes rule evaluation (which mutates ctx) against
	// ResetCounters, called from another goroutine.
	evalMu sync.Mutex
	now    func() time.Time // injectable clock for tests
}

// NewEngine creates an alert engine with the given rules.
func NewEngine(rules []Rule) *Engine {
	return &Engine{
		rules:       rules,
		ctx:         NewRuleContext(),
		subscribers: make(map[string]*Subscriber),
		cooldowns:   make(map[string]time.Time),
		now:         time.Now,
	}
}

// cooldownKey groups alerts of a rule by origin: the source IP, or the
// username for local events (sudo/su) that carry no IP. Keying only by IP
// made every local event share one cooldown, so one user's alert silenced
// the others'.
func cooldownKey(ruleName string, alert *models.Alert) string {
	if alert.SourceIP != "" {
		return ruleName + ":ip:" + alert.SourceIP
	}
	return ruleName + ":user:" + alert.Username
}

// Evaluate checks an event against all rules and broadcasts any triggered alerts.
func (e *Engine) Evaluate(event *models.SecurityEvent) {
	e.evalMu.Lock()
	defer e.evalMu.Unlock()

	for _, rule := range e.rules {
		alert := rule.Evaluate(event, e.ctx)
		if alert == nil {
			continue
		}

		// Check cooldown to prevent alert spam
		key := cooldownKey(rule.Name, alert)
		now := e.now()
		e.mu.Lock()
		lastAlert, exists := e.cooldowns[key]
		if exists && now.Sub(lastAlert) < rule.Cooldown {
			e.mu.Unlock()
			continue
		}
		e.cooldowns[key] = now
		e.mu.Unlock()

		log.Printf("[alert] %s: %s", rule.Name, alert.Message)
		e.broadcast(alert)
	}
}

// Subscribe registers a new WebSocket client to receive alerts.
func (e *Engine) Subscribe(sub *Subscriber) {
	e.mu.Lock()
	e.subscribers[sub.ID] = sub
	e.mu.Unlock()
	log.Printf("[alert] subscriber added: %s (total: %d)", sub.ID, len(e.subscribers))
}

// Unsubscribe removes a WebSocket client.
func (e *Engine) Unsubscribe(id string) {
	e.mu.Lock()
	if sub, ok := e.subscribers[id]; ok {
		close(sub.Chan)
		delete(e.subscribers, id)
	}
	e.mu.Unlock()
}

// broadcast sends an alert to all active subscribers (non-blocking).
func (e *Engine) broadcast(alert *models.Alert) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, sub := range e.subscribers {
		select {
		case sub.Chan <- alert:
		default:
			// Channel full — subscriber too slow, skip to avoid blocking
			log.Printf("[alert] subscriber %s too slow, dropping alert", sub.ID)
		}
	}
}

// ResetCounters clears the brute-force counters. Called periodically.
func (e *Engine) ResetCounters() {
	e.evalMu.Lock()
	e.ctx.RecentFailsByIP = make(map[string]int)
	e.ctx.PortsByIP = make(map[string]map[string]struct{})
	e.evalMu.Unlock()
}
