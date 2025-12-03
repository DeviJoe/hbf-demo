package models

import "time"

// Direction определяет направление трафика
type Direction string

const (
	DirectionIngress Direction = "ingress"
	DirectionEgress  Direction = "egress"
)

// Action определяет действие с пакетом
type Action string

const (
	ActionAllow Action = "allow"
	ActionDrop  Action = "drop"
)

// Protocol определяет сетевой протокол
type Protocol string

const (
	ProtocolTCP  Protocol = "tcp"
	ProtocolUDP  Protocol = "udp"
	ProtocolICMP Protocol = "icmp"
	ProtocolAny  Protocol = "any"
)

// FirewallRule представляет правило фильтрации трафика
type FirewallRule struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Direction   Direction `json:"direction"`
	Action      Action    `json:"action"`
	Protocol    Protocol  `json:"protocol"`
	SourceIP    string    `json:"source_ip"`     // CIDR формат, например "192.168.1.0/24"
	DestIP      string    `json:"dest_ip"`       // CIDR формат
	SourcePort  uint16    `json:"source_port"`   // 0 означает любой порт
	DestPort    uint16    `json:"dest_port"`     // 0 означает любой порт
	Priority    int       `json:"priority"`      // Чем меньше число, тем выше приоритет
	Enabled     bool      `json:"enabled"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RuleEvent представляет событие изменения правил для отправки в event bus
type RuleEvent struct {
	Type      string         `json:"type"` // "create", "update", "delete"
	Rule      *FirewallRule  `json:"rule,omitempty"`
	RuleID    string         `json:"rule_id,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
	NodeID    string         `json:"node_id"` // ID ноды, для которой предназначено правило (пусто = все ноды)
}

// AgentStatus представляет статус агента на ноде
type AgentStatus struct {
	NodeID       string    `json:"node_id"`
	Hostname     string    `json:"hostname"`
	Status       string    `json:"status"` // "online", "offline"
	LastSeen     time.Time `json:"last_seen"`
	RulesApplied int       `json:"rules_applied"`
	Interface    string    `json:"interface"` // Сетевой интерфейс, на котором работает eBPF
}

// Stats представляет статистику работы firewall
type Stats struct {
	NodeID        string `json:"node_id"`
	PacketsBlocked uint64 `json:"packets_blocked"`
	PacketsAllowed uint64 `json:"packets_allowed"`
	BytesBlocked   uint64 `json:"bytes_blocked"`
	BytesAllowed   uint64 `json:"bytes_allowed"`
}
