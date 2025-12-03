// SPDX-License-Identifier: GPL-2.0 OR BSD-3-Clause
/* Упрощенная eBPF firewall программа для демонстрации */

#include <linux/bpf.h>
#include <linux/if_ether.h>
#include <linux/ip.h>
#include <linux/tcp.h>
#include <linux/udp.h>
#include <linux/icmp.h>
#include <linux/in.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>

#define MAX_RULES 100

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

/* Упрощенная структура правила firewall */
struct firewall_rule {
    __u32 source_ip;
    __u32 dest_ip;
    __u32 source_mask;
    __u32 dest_mask;
    __u16 source_port;
    __u16 dest_port;
    __u8  protocol;
    __u8  action;
    __u8  direction;
    __u8  enabled;
    __u32 priority;
    __u64 packet_count;
    __u64 byte_count;
};

/* BPF Map для хранения правил */
struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __type(key, __u32);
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
    __uint(type, BPF_MAP_TYPE_ARRAY);
    __type(key, __u32);
    __type(value, struct stats);
    __uint(max_entries, 1);
} stats_map SEC(".maps");

/* Вспомогательная функция для проверки IP с маской */
static __always_inline int match_ip(__u32 packet_ip, __u32 rule_ip, __u32 mask) {
    if (rule_ip == 0 && mask == 0) {
        return 1;
    }
    return (packet_ip & mask) == (rule_ip & mask);
}

/* Вспомогательная функция для проверки порта */
static __always_inline int match_port(__u16 packet_port, __u16 rule_port) {
    if (rule_port == 0) {
        return 1;
    }
    return packet_port == rule_port;
}

/* Основная функция обработки пакетов для XDP (ingress) */
SEC("xdp")
int xdp_firewall_ingress(struct xdp_md *ctx) {
    void *data_end = (void *)(long)ctx->data_end;
    void *data = (void *)(long)ctx->data;
    
    struct ethhdr *eth = data;
    
    /* Проверка границ для ethernet header */
    if ((void *)(eth + 1) > data_end) {
        return XDP_PASS;
    }
    
    /* Обрабатываем только IPv4 */
    if (eth->h_proto != bpf_htons(ETH_P_IP)) {
        return XDP_PASS;
    }
    
    struct iphdr *ip = (void *)(eth + 1);
    
    /* Проверка границ для IP header */
    if ((void *)(ip + 1) > data_end) {
        return XDP_PASS;
    }
    
    /* Извлекаем базовую информацию */
    __u32 saddr = ip->saddr;
    __u32 daddr = ip->daddr;
    __u8 protocol = ip->protocol;
    __u16 sport = 0, dport = 0;
    
    /* Парсим порты для TCP/UDP */
    if (protocol == PROTO_TCP) {
        struct tcphdr *tcp = (void *)ip + sizeof(struct iphdr);
        if ((void *)(tcp + 1) > data_end) {
            return XDP_PASS;
        }
        sport = bpf_ntohs(tcp->source);
        dport = bpf_ntohs(tcp->dest);
    } else if (protocol == PROTO_UDP) {
        struct udphdr *udp = (void *)ip + sizeof(struct iphdr);
        if ((void *)(udp + 1) > data_end) {
            return XDP_PASS;
        }
        sport = bpf_ntohs(udp->source);
        dport = bpf_ntohs(udp->dest);
    }
    
    __u32 pkt_size = data_end - data;
    
    /* По умолчанию разрешаем */
    int action = ACTION_ALLOW;
    int rule_matched = 0;
    __u32 matched_priority = 0xFFFFFFFF;
    
    /* Проверяем первые 10 правил (упрощение для verifier) */
    #pragma unroll
    for (__u32 rule_id = 0; rule_id < 10; rule_id++) {
        struct firewall_rule *rule = bpf_map_lookup_elem(&rules_map, &rule_id);
        
        if (!rule || !rule->enabled) {
            continue;
        }
        
        /* Проверяем направление */
        if (rule->direction != DIRECTION_INGRESS && rule->direction != 0) {
            continue;
        }
        
        /* Проверяем протокол */
        if (rule->protocol != PROTO_ANY && rule->protocol != protocol) {
            continue;
        }
        
        /* Проверяем IP адреса */
        if (!match_ip(saddr, rule->source_ip, rule->source_mask)) {
            continue;
        }
        
        if (!match_ip(daddr, rule->dest_ip, rule->dest_mask)) {
            continue;
        }
        
        /* Проверяем порты только для TCP/UDP */
        if (protocol == PROTO_TCP || protocol == PROTO_UDP) {
            if (!match_port(sport, rule->source_port)) {
                continue;
            }
            
            if (!match_port(dport, rule->dest_port)) {
                continue;
            }
        }
        
        /* Правило совпало - выбираем с наивысшим приоритетом */
        if (rule->priority < matched_priority) {
            matched_priority = rule->priority;
            action = rule->action;
            rule_matched = 1;
        }
    }
    
    /* Обновляем статистику */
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
    
    /* Применяем действие */
    if (rule_matched && action == ACTION_DROP) {
        return XDP_DROP;
    }
    
    return XDP_PASS;
}

/* Функция для TC (egress) - упрощенная версия */
SEC("tc")
int tc_firewall_egress(struct __sk_buff *skb) {
    /* Для демонстрации просто пропускаем весь трафик */
    /* В production здесь была бы полная логика как в XDP */
    return 0; /* TC_ACT_OK */
}

char _license[] SEC("license") = "GPL";