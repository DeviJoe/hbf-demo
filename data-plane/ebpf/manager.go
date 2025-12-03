package ebpf

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
)

const (
	DirectionIngress = 1
	DirectionEgress  = 2

	ActionDrop  = 0
	ActionAllow = 1

	ProtoTCP  = 6
	ProtoUDP  = 17
	ProtoICMP = 1
	ProtoAny  = 0
)

// Rule представляет правило firewall в формате для eBPF
type Rule struct {
	SourceIP    uint32
	DestIP      uint32
	SourceMask  uint32
	DestMask    uint32
	SourcePort  uint16
	DestPort    uint16
	Protocol    uint8
	Action      uint8
	Direction   uint8
	Enabled     uint8
	Priority    uint32
	PacketCount uint64
	ByteCount   uint64
}

// Stats представляет статистику firewall
type Stats struct {
	PacketsAllowed uint64
	PacketsBlocked uint64
	BytesAllowed   uint64
	BytesBlocked   uint64
}

// Manager управляет eBPF программами и картами
type Manager struct {
	objs      *ebpfObjects
	xdpLink   link.Link
	tcLink    link.Link
	iface     string
	objFile   string
}

// ebpfObjects содержит eBPF объекты (генерируется или создается вручную)
type ebpfObjects struct {
	XdpProgram *ebpf.Program `ebpf:"xdp_firewall_ingress"`
	TcProgram  *ebpf.Program `ebpf:"tc_firewall_egress"`
	RulesMap   *ebpf.Map     `ebpf:"rules_map"`
	StatsMap   *ebpf.Map     `ebpf:"stats_map"`
}

// NewManager создает новый менеджер eBPF
func NewManager(iface string) (*Manager, error) {
	m := &Manager{
		iface:   iface,
		objFile: "/tmp/firewall.o",
	}

	// Компилируем eBPF программу
	if err := m.compileEBPF(); err != nil {
		return nil, fmt.Errorf("failed to compile eBPF: %w", err)
	}

	// Загружаем eBPF объекты
	if err := m.loadEBPF(); err != nil {
		return nil, fmt.Errorf("failed to load eBPF: %w", err)
	}

	// Присоединяем к интерфейсу
	if err := m.attachPrograms(); err != nil {
		m.Close()
		return nil, fmt.Errorf("failed to attach programs: %w", err)
	}

	log.Printf("eBPF programs attached to interface %s", iface)
	return m, nil
}

// compileEBPF компилирует eBPF программу
func (m *Manager) compileEBPF() error {
	log.Println("Compiling eBPF program...")

	// Список возможных путей к исходному файлу
	possiblePaths := []string{
		"./ebpf/firewall.c",
		"/app/ebpf/firewall.c",
		"ebpf/firewall.c",
	}

	var ebpfSource string
	var found bool

	// Ищем файл по всем возможным путям
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			ebpfSource = path
			found = true
			log.Printf("Found eBPF source at: %s", ebpfSource)
			break
		}
	}

	if !found {
		// Показываем текущую директорию для отладки
		cwd, _ := os.Getwd()
		log.Printf("Current working directory: %s", cwd)

		// Показываем содержимое текущей директории
		if files, err := os.ReadDir("."); err == nil {
			log.Println("Files in current directory:")
			for _, file := range files {
				log.Printf("  - %s", file.Name())
			}
		}

		// Показываем содержимое /app если существует
		if files, err := os.ReadDir("/app"); err == nil {
			log.Println("Files in /app:")
			for _, file := range files {
				log.Printf("  - %s", file.Name())
			}
		}

		return fmt.Errorf("eBPF source file not found in any of: %v", possiblePaths)
	}

	// Проверяем наличие clang
	if _, err := exec.LookPath("clang"); err != nil {
		return fmt.Errorf("clang not found: %w", err)
	}

	// Компилируем eBPF программу
	cmd := exec.Command("clang",
		"-O2",
		"-g",
		"-target", "bpf",
		"-c", ebpfSource,
		"-o", m.objFile,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("clang failed: %w, output: %s", err, string(output))
	}

	log.Println("eBPF program compiled successfully")
	return nil
}

// loadEBPF загружает скомпилированную eBPF программу
func (m *Manager) loadEBPF() error {
	log.Println("Loading eBPF objects...")

	// Загружаем объектный файл
	spec, err := ebpf.LoadCollectionSpec(m.objFile)
	if err != nil {
		return fmt.Errorf("failed to load collection spec: %w", err)
	}

	// Создаем объекты
	m.objs = &ebpfObjects{}

	coll, err := ebpf.NewCollection(spec)
	if err != nil {
		return fmt.Errorf("failed to create collection: %w", err)
	}

	// Получаем программы
	m.objs.XdpProgram = coll.Programs["xdp_firewall_ingress"]
	if m.objs.XdpProgram == nil {
		return fmt.Errorf("XDP program not found")
	}

	m.objs.TcProgram = coll.Programs["tc_firewall_egress"]
	if m.objs.TcProgram == nil {
		log.Println("Warning: TC program not found, only XDP will be used")
	}

	// Получаем карты
	m.objs.RulesMap = coll.Maps["rules_map"]
	if m.objs.RulesMap == nil {
		return fmt.Errorf("rules map not found")
	}

	m.objs.StatsMap = coll.Maps["stats_map"]
	if m.objs.StatsMap == nil {
		return fmt.Errorf("stats map not found")
	}

	log.Println("eBPF objects loaded successfully")
	return nil
}

// attachPrograms присоединяет eBPF программы к интерфейсу
func (m *Manager) attachPrograms() error {
	log.Printf("Attaching programs to interface %s...", m.iface)

	// Получаем интерфейс
	iface, err := net.InterfaceByName(m.iface)
	if err != nil {
		return fmt.Errorf("failed to get interface: %w", err)
	}

	// Присоединяем XDP программу (ingress)
	m.xdpLink, err = link.AttachXDP(link.XDPOptions{
		Program:   m.objs.XdpProgram,
		Interface: iface.Index,
	})
	if err != nil {
		return fmt.Errorf("failed to attach XDP program: %w", err)
	}

	log.Printf("XDP program attached to %s (ingress)", m.iface)

	// TC программу пока пропускаем для упрощения демо
	// В production нужно настроить TC qdisc и присоединить программу

	return nil
}

// AddRule добавляет правило в eBPF карту
func (m *Manager) AddRule(id uint32, rule *Rule) error {
	key := id
	value := rule

	if err := m.objs.RulesMap.Put(&key, value); err != nil {
		return fmt.Errorf("failed to add rule: %w", err)
	}

	log.Printf("Rule %d added to eBPF map", id)
	return nil
}

// UpdateRule обновляет существующее правило
func (m *Manager) UpdateRule(id uint32, rule *Rule) error {
	return m.AddRule(id, rule) // В BPF картах Put работает как update
}

// DeleteRule удаляет правило из eBPF карты
func (m *Manager) DeleteRule(id uint32) error {
	key := id

	if err := m.objs.RulesMap.Delete(&key); err != nil {
		return fmt.Errorf("failed to delete rule: %w", err)
	}

	log.Printf("Rule %d deleted from eBPF map", id)
	return nil
}

// GetStats возвращает статистику firewall
func (m *Manager) GetStats() (*Stats, error) {
	var key uint32 = 0
	var stats Stats

	if err := m.objs.StatsMap.Lookup(&key, &stats); err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return &stats, nil
}

// ParseCIDR конвертирует CIDR в IP и маску для eBPF
func ParseCIDR(cidr string) (uint32, uint32, error) {
	if cidr == "" || cidr == "0.0.0.0/0" {
		return 0, 0, nil
	}

	_, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		// Пробуем как обычный IP
		ip := net.ParseIP(cidr)
		if ip == nil {
			return 0, 0, fmt.Errorf("invalid IP or CIDR: %s", cidr)
		}
		ip = ip.To4()
		if ip == nil {
			return 0, 0, fmt.Errorf("only IPv4 is supported")
		}
		ipUint := binary.BigEndian.Uint32(ip)
		return ipUint, 0xFFFFFFFF, nil
	}

	ip := ipnet.IP.To4()
	if ip == nil {
		return 0, 0, fmt.Errorf("only IPv4 is supported")
	}

	ipUint := binary.BigEndian.Uint32(ip)
	maskUint := binary.BigEndian.Uint32(ipnet.Mask)

	return ipUint, maskUint, nil
}

// ProtocolToInt конвертирует строковое имя протокола в число
func ProtocolToInt(proto string) uint8 {
	switch proto {
	case "tcp":
		return ProtoTCP
	case "udp":
		return ProtoUDP
	case "icmp":
		return ProtoICMP
	default:
		return ProtoAny
	}
}

// DirectionToInt конвертирует направление в число
func DirectionToInt(direction string) uint8 {
	switch direction {
	case "ingress":
		return DirectionIngress
	case "egress":
		return DirectionEgress
	default:
		return DirectionIngress
	}
}

// ActionToInt конвертирует действие в число
func ActionToInt(action string) uint8 {
	switch action {
	case "drop":
		return ActionDrop
	case "allow":
		return ActionAllow
	default:
		return ActionAllow
	}
}

// Close закрывает и отсоединяет eBPF программы
func (m *Manager) Close() error {
	log.Println("Detaching eBPF programs...")

	if m.xdpLink != nil {
		if err := m.xdpLink.Close(); err != nil {
			log.Printf("Failed to detach XDP link: %v", err)
		}
	}

	if m.tcLink != nil {
		if err := m.tcLink.Close(); err != nil {
			log.Printf("Failed to detach TC link: %v", err)
		}
	}

	// Удаляем временный объектный файл
	if m.objFile != "" {
		os.Remove(m.objFile)
	}

	log.Println("eBPF programs detached")
	return nil
}
