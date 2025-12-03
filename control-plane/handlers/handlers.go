package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"time"

	"control-plane/models"
	"control-plane/publisher"
	"control-plane/storage"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// Handler содержит зависимости для обработки HTTP запросов
type Handler struct {
	storage   *storage.Storage
	publisher *publisher.Publisher
}

// New создает новый Handler
func New(store *storage.Storage, pub *publisher.Publisher) *Handler {
	return &Handler{
		storage:   store,
		publisher: pub,
	}
}

// GetRules возвращает все правила
func (h *Handler) GetRules(w http.ResponseWriter, r *http.Request) {
	rules := h.storage.GetAll()

	// Сортируем по приоритету
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Priority < rules[j].Priority
	})

	respondJSON(w, http.StatusOK, rules)
}

// GetRule возвращает конкретное правило
func (h *Handler) GetRule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	rule, err := h.storage.Get(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Rule not found")
		return
	}

	respondJSON(w, http.StatusOK, rule)
}

// CreateRule создает новое правило
func (h *Handler) CreateRule(w http.ResponseWriter, r *http.Request) {
	var rule models.FirewallRule

	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Генерируем ID если не указан
	if rule.ID == "" {
		rule.ID = uuid.New().String()
	}

	// Устанавливаем значения по умолчанию
	if rule.Enabled {
		rule.Enabled = true
	}

	if err := h.storage.Create(&rule); err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}

	// Публикуем событие создания правила
	event := &models.RuleEvent{
		Type:   "create",
		Rule:   &rule,
		RuleID: rule.ID,
	}

	if err := h.publisher.PublishRuleEvent(event); err != nil {
		log.Printf("Failed to publish rule create event: %v", err)
	}

	respondJSON(w, http.StatusCreated, rule)
}

// UpdateRule обновляет существующее правило
func (h *Handler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var rule models.FirewallRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	rule.ID = id

	if err := h.storage.Update(&rule); err != nil {
		respondError(w, http.StatusNotFound, "Rule not found")
		return
	}

	// Публикуем событие обновления правила
	event := &models.RuleEvent{
		Type:   "update",
		Rule:   &rule,
		RuleID: rule.ID,
	}

	if err := h.publisher.PublishRuleEvent(event); err != nil {
		log.Printf("Failed to publish rule update event: %v", err)
	}

	respondJSON(w, http.StatusOK, rule)
}

// DeleteRule удаляет правило
func (h *Handler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if err := h.storage.Delete(id); err != nil {
		respondError(w, http.StatusNotFound, "Rule not found")
		return
	}

	// Публикуем событие удаления правила
	event := &models.RuleEvent{
		Type:   "delete",
		RuleID: id,
	}

	if err := h.publisher.PublishRuleEvent(event); err != nil {
		log.Printf("Failed to publish rule delete event: %v", err)
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Rule deleted successfully"})
}

// GetStats возвращает статистику (заглушка для демо)
func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	// В реальной системе здесь бы собирались данные с агентов
	stats := map[string]interface{}{
		"total_rules":      h.storage.Count(),
		"packets_blocked":  12543,
		"packets_allowed":  98765,
		"active_agents":    2,
		"last_update":      time.Now().Format(time.RFC3339),
	}

	respondJSON(w, http.StatusOK, stats)
}

// HealthCheck проверяет здоровье сервиса
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// respondJSON отправляет JSON ответ
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// respondError отправляет ошибку в JSON формате
func respondError(w http.ResponseWriter, statusCode int, message string) {
	respondJSON(w, statusCode, map[string]string{"error": message})
}
