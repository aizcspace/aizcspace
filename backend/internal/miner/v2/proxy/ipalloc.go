// Package proxy provides IP allocation for residential proxies
package proxy

import (
	"context"
	"errors"
	"net"
	"sync"
)

// IPAllocator handles IP address allocation for proxies
type IPAllocator struct {
	mu        sync.Mutex
	subnets   map[string]*subnet
	allocated map[string]allocRecord
}

type subnet struct {
	startIP net.IP
	endIP   net.IP
	used    map[string]bool
}

type allocRecord struct {
	country string
	isp     string
}

// NewIPAllocator creates a new IP allocator
func NewIPAllocator() *IPAllocator {
	return &IPAllocator{
		subnets:   make(map[string]*subnet),
		allocated: make(map[string]allocRecord),
	}
}

// AddSubnet adds a subnet pool for allocation
func (a *IPAllocator) AddSubnet(name, startIP, endIP string) error {
	start := net.ParseIP(startIP)
	end := net.ParseIP(endIP)
	if start == nil || end == nil {
		return errors.New("invalid IP range")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.subnets[name] = &subnet{
		startIP: start,
		endIP:   end,
		used:    make(map[string]bool),
	}
	return nil
}

// AllocateIP allocates an IP address from a pool
func (a *IPAllocator) AllocateIP(ctx context.Context, country, isp string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	key := country + "/" + isp
	if key == "/" {
		key = "default"
	}

	s, ok := a.subnets[key]
	if !ok {
		s, ok = a.subnets["default"]
		if !ok {
			s = &subnet{
				startIP: net.ParseIP("203.0.113.1"),
				endIP:   net.ParseIP("203.0.113.254"),
				used:    make(map[string]bool),
			}
			a.subnets["default"] = s
		}
	}

	ip := a.findNextAvailableIP(s)
	if ip == "" {
		return "", ErrNoIPAvailable
	}

	s.used[ip] = true
	a.allocated[ip] = allocRecord{country: country, isp: isp}
	return ip, nil
}

// findNextAvailableIP finds the next free IP in a subnet
func (a *IPAllocator) findNextAvailableIP(s *subnet) string {
	for ip := cloneIP(s.startIP); !ip.Equal(s.endIP) && len(s.used) < 65536; incrementIP(ip) {
		ipStr := ip.String()
		if !s.used[ipStr] {
			return ipStr
		}
	}
	endStr := s.endIP.String()
	if !s.used[endStr] {
		return endStr
	}
	return ""
}

// ReleaseIP releases an allocated IP address
func (a *IPAllocator) ReleaseIP(ip string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	delete(a.allocated, ip)
	for _, s := range a.subnets {
		delete(s.used, ip)
	}
	return nil
}

// ValidateIP validates if an IP is available and valid
func (a *IPAllocator) ValidateIP(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	for _, s := range a.subnets {
		if s.used[ip] {
			return false
		}
		if ipInRange(parsed, s.startIP, s.endIP) {
			return true
		}
	}
	return len(a.subnets) == 0
}

func ipInRange(ip, start, end net.IP) bool {
	for i := range ip {
		if ip[i] < start[i] {
			return false
		}
		if ip[i] > end[i] {
			return false
		}
		if ip[i] > start[i] && ip[i] < end[i] {
			return true
		}
	}
	return ip.Equal(start) || ip.Equal(end)
}

func cloneIP(ip net.IP) net.IP {
	dup := make(net.IP, len(ip))
	copy(dup, ip)
	return dup
}

func incrementIP(ip net.IP) {
	for i := len(ip) - 1; i >= 0; i-- {
		ip[i]++
		if ip[i] != 0 {
			break
		}
	}
}

// ErrNoIPAvailable is returned when no IP is available in pool
var ErrNoIPAvailable = errors.New("no IP available in pool")
