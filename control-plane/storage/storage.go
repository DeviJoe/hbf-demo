package storage

import (
	"errors"
	"sync"
	"time"

	"control-plane/models"
)

var (
	ErrRuleNotFound = errors.New("rule not found")
	ErrRuleExists   = errors.New("rule already exists")
)

// Storage представляет in-memory хранилище правил firewall
type Storage struct {
	mu    sync.RWMutex
	rules map[string]*models.FirewallRule
}

// New создает новое хранилище
func New() *Storage {
	return &Storage{
		rules: make(map[string]*models.FirewallRule),
	}
}

// Create создает новое правило
func (s *Storage) Create(rule *models.FirewallRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.rules[rule.ID]; exists {
		return ErrRuleExists
	}

	now := time.Now()
	rule.CreatedAt = now
	rule.UpdatedAt = now
	s.rules[rule.ID] = rule

	return nil
}

// Get возвращает правило по ID
func (s *Storage) Get(id string) (*models.FirewallRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rule, exists := s.rules[id]
	if !exists {
		return nil, ErrRuleNotFound
	}

	return rule, nil
}

// GetAll возвращает все правила
func (s *Storage) GetAll() []*models.FirewallRule {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rules := make([]*models.FirewallRule, 0, len(s.rules))
	for _, rule := range s.rules {
		rules = append(rules, rule)
	}

	return rules
}

// Update обновляет существующее правило
func (s *Storage) Update(rule *models.FirewallRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.rules[rule.ID]; !exists {
		return ErrRuleNotFound
	}

	rule.UpdatedAt = time.Now()
	s.rules[rule.ID] = rule

	return nil
}

// Delete удаляет правило по ID
func (s *Storage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.rules[id]; !exists {
		return ErrRuleNotFound
	}

	delete(s.rules, id)
	return nil
}

// Count возвращает количество правил
func (s *Storage) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.rules)
}
