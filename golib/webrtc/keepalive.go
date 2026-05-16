package webrtc

import (
	"math/rand"
	"net"
	"sync"
	"time"

	"github.com/pion/stun/v2"

	"natproxy/golib/applog"
)

// StartSTUNKeepalive periodically pings a rotating set of STUN servers to keep
// the NAT binding alive. Close the returned channel to stop it.
//
// We send an immediate probe on startup, then continue on a jittered cadence.
// Rotating across multiple servers avoids pinning reliability to a single STUN
// endpoint and refreshes NAT state even when one provider is blocked.
func StartSTUNKeepalive(conn net.PacketConn, stunServers []string, interval time.Duration) chan struct{} {
	stop := make(chan struct{})

	go func() {
		resolved := resolveKeepaliveServers(stunServers)
		if len(resolved) == 0 {
			applog.Warn("stun-keepalive: no reachable STUN servers, exiting")
			return
		}

		applog.Infof("stun-keepalive: started (interval=%v, servers=%d)", interval, len(resolved))
		defer applog.Info("stun-keepalive: stopped")

		timer := time.NewTimer(0)
		defer timer.Stop()

		nextIdx := 0
		for {
			select {
			case <-stop:
				return
			case <-timer.C:
				nextIdx = sendKeepaliveBurst(conn, resolved, nextIdx)
				resetTimer(timer, jitterKeepalive(interval))
			}
		}
	}()

	return stop
}

func resolveKeepaliveServers(stunServers []string) []*net.UDPAddr {
	seen := make(map[string]struct{})
	addrs := make([]*net.UDPAddr, 0, len(stunServers))
	for _, s := range stunServers {
		if s == "" {
			continue
		}
		addr, err := net.ResolveUDPAddr("udp4", s)
		if err != nil {
			applog.Warnf("stun-keepalive: resolve %s: %v", s, err)
			continue
		}
		key := addr.String()
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		addrs = append(addrs, addr)
	}
	return addrs
}

func sendKeepaliveBurst(conn net.PacketConn, addrs []*net.UDPAddr, start int) int {
	if len(addrs) == 0 {
		return 0
	}

	burst := 2
	if len(addrs) < burst {
		burst = len(addrs)
	}

	var wg sync.WaitGroup
	for i := 0; i < burst; i++ {
		idx := (start + i) % len(addrs)
		addr := addrs[idx]
		wg.Add(1)
		go func(a *net.UDPAddr) {
			defer wg.Done()
			msg := stun.MustBuild(stun.TransactionID, stun.BindingRequest)
			if _, err := conn.WriteTo(msg.Raw, a); err != nil {
				applog.Warnf("stun-keepalive: send to %s: %v", a, err)
			}
		}(addr)
	}
	wg.Wait()
	return (start + burst) % len(addrs)
}

func jitterKeepalive(interval time.Duration) time.Duration {
	if interval <= 0 {
		return 20 * time.Second
	}
	jitter := time.Duration((rand.Float64()*0.30 - 0.15) * float64(interval))
	if interval+jitter < 5*time.Second {
		return 5 * time.Second
	}
	return interval + jitter
}

func resetTimer(timer *time.Timer, d time.Duration) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
	timer.Reset(d)
}
