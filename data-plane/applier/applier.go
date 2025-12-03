package applier

import (
	"fmt"
	"log"
	"strconv"
	"sync"

	"data-plane/consumer"
	"data-plane/ebpf"
)

// Applier применяет правила firewall в eBPF
type Applier struct {
	mu      sync.RWMutex
	manager *ebpf.Manager
	rules   map[string]uint32 // rule_id -> internal_id mapping
	nextID  uint32
}

// New создает новый Applier
func New(manager *ebpf.Manager) *Applier {
	return &Applier{
		manager: manager,
		rules:   make(map[string]uint32),
		nextID:  1,
	}
}

// HandleRuleCreate обрабатывает создание правила
func (a *Applier) HandleRuleCreate(rule *consumer.FirewallRule) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Проверяем, не существует ли уже такое правило
	if _, exists := a.rules[rule.ID]; exists {
		return fmt.Errorf("rule %s already exists", rule.ID)
	}

	// Конвертируем правило в eBPF формат
	ebpfRule, err := a.convertRule(rule)
	if err != nil {
		return fmt.Errorf("failed to convert rule: %w", err)
	}

	// Назначаем внутренний ID
	internalID := a.nextID
	a.nextID++

	// Добавляем в eBPF
	if err := a.manager.AddRule(internalID, ebpfRule); err != nil {
		return fmt.Errorf("failed to add rule to eBPF: %w", err)
	}

	// Сохраняем маппинг
	a.rules[rule.ID] = internalID

	log.Printf("Applied rule: %s (internal ID: %d, priority: %d)", rule.Name, internalID, rule.Priority)
	return nil
}

// HandleRuleUpdate обрабатывает обновление правила
func (a *Applier) HandleRuleUpdate(rule *consumer.FirewallRule) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Получаем внутренний ID
	internalID, exists := a.rules[rule.ID]
	if !exists {
		// Если правило не существует, создаем его
		a.mu.Unlock()
		return a.HandleRuleCreate(rule)
	}

	// Конвертируем правило в eBPF формат
	ebpfRule, err := a.convertRule(rule)
	if err != nil {
		return fmt.Errorf("failed to convert rule: %w", err)
	}

	// Обновляем в eBPF
	if err := a.manager.UpdateRule(internalID, ebpfRule); err != nil {
		return fmt.Errorf("failed to update rule in eBPF: %w", err)
	}

	log.Printf("Updated rule: %s (internal ID: %d)", rule.Name, internalID)
	return nil
}

// HandleRuleDelete обрабатывает удаление правила
func (a *Applier) HandleRuleDelete(ruleID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Получаем внутренний ID
	internalID, exists := a.rules[ruleID]
	if !exists {
		return fmt.Errorf("rule %s not found", ruleID)
	}

	// Удаляем из eBPF
	if err := a.manager.DeleteRule(internalID); err != nil {
		return fmt.Errorf("failed to delete rule from eBPF: %w", err)
	}

	// Удаляем из маппинга
	delete(a.rules, ruleID)

	log.Printf("Deleted rule: %s (internal ID: %d)", ruleID, internalID)
	return nil
}

// convertRule конвертирует правило из API формата в eBPF формат
func (a *Applier) convertRule(rule *consumer.FirewallRule) (*ebpf.Rule, error) {
	ebpfRule := &ebpf.Rule{
		SourcePort: rule.SourcePort,
		DestPort:   rule.DestPort,
		Protocol:   ebpf.ProtocolToInt(rule.Protocol),
		Action:     ebpf.ActionToInt(rule.Action),
		Direction:  ebpf.DirectionToInt(rule.Direction),
		Priority:   uint32(rule.Priority),
	}

	// Устанавливаем флаг enabled
	if rule.Enabled {
		ebpfRule.Enabled = 1
	} else {
		ebpfRule.Enabled = 0
	}

	// Парсим source IP
	if rule.SourceIP != "" {
		sourceIP, sourceMask, err := ebpf.ParseCIDR(rule.SourceIP)
		if err != nil {
			return nil, fmt.Errorf("invalid source IP: %w", err)
		}
		ebpfRule.SourceIP = sourceIP
		ebpfRule.SourceMask = sourceMask
	}

	// Парсим destination IP
	if rule.DestIP != "" {
		destIP, destMask, err := ebpf.ParseCIDR(rule.DestIP)
		if err != nil {
			return nil, fmt.Errorf("invalid dest IP: %w", err)
		}
		ebpfRule.DestIP = destIP
		ebpfRule.DestMask = destMask
	}

	return ebpfRule, nil
}

// GetStats возвращает статистику firewall
func (a *Applier) GetStats() (*ebpf.Stats, error) {
	return a.manager.GetStats()
}

// GetRuleCount возвращает количество активных правил
func (a *Applier) GetRuleCount() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.rules)
}

// convertRuleID конвертирует строковый ID в uint32
func convertRuleID(id string) (uint32, error) {
	val, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid rule ID: %w", err)
	}
	return uint32(val), nil
}
