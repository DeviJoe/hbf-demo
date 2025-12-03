// SPDX-License-Identifier: GPL-2.0 OR BSD-3-Clause
/* eBPF firewall program для фильтрации пакетов на уровне XDP/TC */

#include <linux/bpf.h>
#include <linux/if_ether.h>
#include <linux/ip.h>
#include <linux/ipv6.h>
#include <linux/tcp.h>
#include <linux/udp.h>
#include <linux/icmp.h>
#include <linux/in.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>

#define MAX_RULES 1024
#define IP_FRAGMENTED 65343

/* Направление трафика */
#define DIRECTION_INGRESS 1
#define DIRECTION_EGRESS  2

/* Действия */
#define ACTION_DROP  0
#define ACTION_ALLOW 1

/* Протоколы */
#define PROTO_TCP  6
#define PROTO_UDP  17
#define PROTO_ICMP 1
#define PROTO_ANY  0

/* Структура правила firewall */
struct firewall_rule {
    __u32 source_ip;      // Исходный IP (network byte order)
    __u32 dest_ip;        // IP назначения (network byte order)
    __u32 source_mask;    // Маска для source IP
    __u32 dest_mask;      // Маска для dest IP
    __u16 source_port;    // Исходный порт (0 = любой)
    __u16 dest_port;      // Порт назначения (0 = любой)
    __u8  protocol;       // Протокол (tcp/udp/icmp/any)
    __u8  action;         // Действие (drop/allow)
    __u8  direction;      // Направление (ingress/egress)
    __u8  enabled;        // Включено ли правило
    __u32 priority;       // Приоритет (меньше = выше приоритет)
    __u64 packet_count;   // Счетчик пакетов
    __u64 byte_count;     // Счетчик байтов
};

/* BPF Maps */
struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __type(key, __u32);   // Rule ID
    __type(value, struct firewall_rule);
    __uint(max_entries, MAX_RULES);
} rules_map SEC(".maps");

/* Статистика */
struct stats {
    __u64 packets_allowed;
    __u64 packets_blocked;
    __u64 bytes_allowed;
    __u64 bytes_blocked;
};

struct {
    __uint(type, BPF_MAP_TYPE_PERCPU_ARRAY);
    __type(key, __u32);
    __type(value, struct stats);
    __uint(max_entries, 1);
} stats_map SEC(".maps");

/* Вспомогательная функция для проверки IP с маской */
static __always_inline int match_ip(__u32 packet_ip, __u32 rule_ip, __u32 mask) {
    if (rule_ip == 0 && mask == 0) {
        return 1; // 0.0.0.0/0 - любой IP
    }
    return (packet_ip & mask) == (rule_ip & mask);
}

/* Вспомогательная функция для проверки порта */
static __always_inline int match_port(__u16 packet_port, __u16 rule_port) {
    if (rule_port == 0) {
        return 1; // 0 означает любой порт
    }
    return packet_port == rule_port;
}

/* Парсинг TCP заголовка */
static __always_inline int parse_tcp(void *data, void *data_end, 
                                     __u16 *sport, __u16 *dport) {
    struct tcphdr *tcp = data;
    
    if ((void *)(tcp + 1) > data_end) {
        return -1;
    }
    
    *sport = bpf_ntohs(tcp->source);
    *dport = bpf_ntohs(tcp->dest);
    return 0;
}

/* Парсинг UDP заголовка */
static __always_inline int parse_udp(void *data, void *data_end,
                                     __u16 *sport, __u16 *dport) {
    struct udphdr *udp = data;
    
    if ((void *)(udp + 1) > data_end) {
        return -1;
    }
    
    *sport = bpf_ntohs(udp->source);
    *dport = bpf_ntohs(udp->dest);
    return 0;
}

/* Проверка правила против пакета */
static __always_inline int check_rule(struct firewall_rule *rule,
                                      __u32 saddr, __u32 daddr,
                                      __u16 sport, __u16 dport,
                                      __u8 protocol, __u8 direction) {
    // Проверяем, включено ли правило
    if (!rule->enabled) {
        return 0;
    }
    
    // Проверяем направление
    if (rule->direction != direction && rule->direction != 0) {
        return 0;
    }
    
    // Проверяем протокол
    if (rule->protocol != PROTO_ANY && rule->protocol != protocol) {
        return 0;
    }
    
    // Проверяем IP адреса
    if (!match_ip(saddr, rule->source_ip, rule->source_mask)) {
        return 0;
    }
    
    if (!match_ip(daddr, rule->dest_ip, rule->dest_mask)) {
        return 0;
    }
    
    // Проверяем порты (только для TCP/UDP)
    if (protocol == PROTO_TCP || protocol == PROTO_UDP) {
        if (!match_port(sport, rule->source_port)) {
            return 0;
        }
        
        if (!match_port(dport, rule->dest_port)) {
            return 0;
        }
    }
    
    // Правило совпало
    return 1;
}

/* Основная функция обработки пакетов для XDP (ingress) */
SEC("xdp")
int xdp_firewall_ingress(struct xdp_md *ctx) {
    void *data_end = (void *)(long)ctx->data_end;
    void *data = (void *)(long)ctx->data;
    
    struct ethhdr *eth = data;
    if ((void *)(eth + 1) > data_end) {
        return XDP_PASS;
    }
    
    // Обрабатываем только IPv4
    if (eth->h_proto != bpf_htons(ETH_P_IP)) {
        return XDP_PASS;
    }
    
    struct iphdr *ip = (void *)(eth + 1);
    if ((void *)(ip + 1) > data_end) {
        return XDP_PASS;
    }
    
    __u32 saddr = ip->saddr;
    __u32 daddr = ip->daddr;
    __u8 protocol = ip->protocol;
    __u16 sport = 0, dport = 0;
    
    // Парсим порты для TCP/UDP
    void *l4_hdr = (void *)ip + (ip->ihl * 4);
    
    if (protocol == PROTO_TCP) {
        if (parse_tcp(l4_hdr, data_end, &sport, &dport) < 0) {
            return XDP_PASS;
        }
    } else if (protocol == PROTO_UDP) {
        if (parse_udp(l4_hdr, data_end, &sport, &dport) < 0) {
            return XDP_PASS;
        }
    }
    
    __u32 pkt_size = data_end - data;
    
    // Проходим по всем правилам (в реальности нужно отсортировать по priority)
    // Для демо проверяем первые несколько правил
    struct firewall_rule *rule;
    int action = ACTION_ALLOW; // По умолчанию разрешаем
    int rule_matched = 0;
    __u32 matched_priority = 9999999;
    
    // Итерируемся по правилам
    for (__u32 rule_id = 0; rule_id < 100; rule_id++) {
        rule = bpf_map_lookup_elem(&rules_map, &rule_id);
        if (!rule) {
            continue;
        }
        
        if (check_rule(rule, saddr, daddr, sport, dport, protocol, DIRECTION_INGRESS)) {
            // Выбираем правило с наивысшим приоритетом
            if (rule->priority < matched_priority) {
                matched_priority = rule->priority;
                action = rule->action;
                rule_matched = 1;
                
                // Обновляем счетчики правила
                __sync_fetch_and_add(&rule->packet_count, 1);
                __sync_fetch_and_add(&rule->byte_count, pkt_size);
            }
        }
    }
    
    // Обновляем общую статистику
    __u32 stats_key = 0;
    struct stats *st = bpf_map_lookup_elem(&stats_map, &stats_key);
    if (st) {
        if (action == ACTION_DROP) {
            __sync_fetch_and_add(&st->packets_blocked, 1);
            __sync_fetch_and_add(&st->bytes_blocked, pkt_size);
        } else {
            __sync_fetch_and_add(&st->packets_allowed, 1);
            __sync_fetch_and_add(&st->bytes_allowed, pkt_size);
        }
    }
    
    // Применяем действие
    if (rule_matched && action == ACTION_DROP) {
        return XDP_DROP;
    }
    
    return XDP_PASS;
}

/* Функция для TC (egress) */
SEC("tc")
int tc_firewall_egress(struct __sk_buff *skb) {
    void *data_end = (void *)(long)skb->data_end;
    void *data = (void *)(long)skb->data;
    
    struct ethhdr *eth = data;
    if ((void *)(eth + 1) > data_end) {
        return 0; // TC_ACT_OK
    }
    
    // Обрабатываем только IPv4
    if (eth->h_proto != bpf_htons(ETH_P_IP)) {
        return 0; // TC_ACT_OK
    }
    
    struct iphdr *ip = (void *)(eth + 1);
    if ((void *)(ip + 1) > data_end) {
        return 0; // TC_ACT_OK
    }
    
    __u32 saddr = ip->saddr;
    __u32 daddr = ip->daddr;
    __u8 protocol = ip->protocol;
    __u16 sport = 0, dport = 0;
    
    // Парсим порты для TCP/UDP
    void *l4_hdr = (void *)ip + (ip->ihl * 4);
    
    if (protocol == PROTO_TCP) {
        if (parse_tcp(l4_hdr, data_end, &sport, &dport) < 0) {
            return 0; // TC_ACT_OK
        }
    } else if (protocol == PROTO_UDP) {
        if (parse_udp(l4_hdr, data_end, &sport, &dport) < 0) {
            return 0; // TC_ACT_OK
        }
    }
    
    __u32 pkt_size = data_end - data;
    
    // Проверяем правила egress
    struct firewall_rule *rule;
    int action = ACTION_ALLOW;
    int rule_matched = 0;
    __u32 matched_priority = 9999999;
    
    for (__u32 rule_id = 0; rule_id < 100; rule_id++) {
        rule = bpf_map_lookup_elem(&rules_map, &rule_id);
        if (!rule) {
            continue;
        }
        
        if (check_rule(rule, saddr, daddr, sport, dport, protocol, DIRECTION_EGRESS)) {
            if (rule->priority < matched_priority) {
                matched_priority = rule->priority;
                action = rule->action;
                rule_matched = 1;
                
                __sync_fetch_and_add(&rule->packet_count, 1);
                __sync_fetch_and_add(&rule->byte_count, pkt_size);
            }
        }
    }
    
    // Обновляем статистику
    __u32 stats_key = 0;
    struct stats *st = bpf_map_lookup_elem(&stats_map, &stats_key);
    if (st) {
        if (action == ACTION_DROP) {
            __sync_fetch_and_add(&st->packets_blocked, 1);
            __sync_fetch_and_add(&st->bytes_blocked, pkt_size);
        } else {
            __sync_fetch_and_add(&st->packets_allowed, 1);
            __sync_fetch_and_add(&st->bytes_allowed, pkt_size);
        }
    }
    
    if (rule_matched && action == ACTION_DROP) {
        return 2; // TC_ACT_SHOT (drop)
    }
    
    return 0; // TC_ACT_OK (pass)
}

char _license[] SEC("license") = "GPL";