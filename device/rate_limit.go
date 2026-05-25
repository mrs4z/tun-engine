/* SPDX-License-Identifier: MIT
 *
 * Copyright © 2026 Potok VPN. All rights reserved.
 */

package device

import (
	"context"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

// Per-peer download throttle — applied on the SEND path (server → peer
// over the wg interface) which the client experiences as download
// bandwidth. Used to enforce the LTE quota throttle from the backend's
// LteQuotaEnforcementListener: when a paying user exhausts their LTE
// quota, the agent issues a UAPI `rate_limit=N` command on the peer and
// further packets queue up at N bytes/sec until the throttle is lifted
// (`rate_limit=0`).
//
// Why per-peer (not per-IP-via-tc): keeps enforcement in the same
// process that already owns the peer state, survives `ip link` recreate
// as long as the userspace process stays up, and avoids a dependency
// on iproute2/tc being installed and matching kernel versions. Trade-
// off is that the limit only applies to tunnel traffic (which is
// exactly what we want — we don't shape API/control plane traffic).
//
// Token bucket: golang.org/x/time/rate.Limiter. We treat 1 token = 1
// byte of plaintext payload (the IP packet size BEFORE WireGuard
// encryption adds its 32-byte overhead). The user-visible "5 Mbit/s"
// is preserved within ~1% on typical MTUs and matches what speedtest
// will measure on the tunnel.
//
// Burst sizing: 1× rate per second. That gives ~1s smoothing — long
// enough to handle bursty TCP slow-start without packet loss but short
// enough that real-time games / video calls still feel the configured
// cap.

// peerRateState lives on the Peer struct. Nil-pointer-load means
// "no rate limit configured — pass through".
type peerRateState struct {
	bytesPerSec uint64
	limiter     *rate.Limiter
}

// SetRateLimit installs (or removes) the per-peer throttle. bytesPerSec=0
// removes any existing limit. Safe for concurrent use — atomically swaps
// the limiter pointer.
//
// Called from device/uapi.go on `rate_limit=N` line and from the agent
// path when it pushes a fresh state on reconnect.
func (peer *Peer) SetRateLimit(bytesPerSec uint64) {
	if bytesPerSec == 0 {
		peer.rateLimit.Store((*peerRateState)(nil))
		return
	}
	// Burst = 1 second worth of bytes. Capped at 256 KiB minimum so even
	// 1 byte/sec test limits (used by free-traffic walled-garden mode)
	// don't reject single-MTU bursts outright — instead they meter to
	// near-zero throughput while still letting handshakes/keepalives
	// trickle through.
	burst := int(bytesPerSec)
	if burst < 256*1024 {
		burst = 256 * 1024
	}
	st := &peerRateState{
		bytesPerSec: bytesPerSec,
		limiter:     rate.NewLimiter(rate.Limit(bytesPerSec), burst),
	}
	peer.rateLimit.Store(st)
}

// RateLimitBytesPerSec returns the currently configured limit, or 0
// when unthrottled. Used by UAPI Get and by the agent when surfacing
// the limit in heartbeat acks.
func (peer *Peer) RateLimitBytesPerSec() uint64 {
	st := peer.rateLimit.Load()
	if st == nil {
		return 0
	}
	return st.bytesPerSec
}

// waitForRateBudget blocks until N bytes of budget are available for the
// peer. No-op if the peer is unthrottled. Cancellation-aware via the
// device's context so a device close lifts every pending peer waiter.
//
// We tolerate small payload errors (>burst) by capping the request at
// burst size — rate.Limiter would otherwise return an error for n>burst,
// and dropping the packet entirely on a too-large MTU is worse than
// letting it through with a one-burst delay.
func (peer *Peer) waitForRateBudget(ctx context.Context, n int) {
	st := peer.rateLimit.Load()
	if st == nil || st.limiter == nil {
		return
	}
	if n <= 0 {
		return
	}
	maxBurst := st.limiter.Burst()
	if n > maxBurst {
		n = maxBurst
	}
	// WaitN returns nil if there are enough tokens immediately, otherwise
	// sleeps until the deadline is reached. We don't surface the error —
	// the only failure mode in practice is ctx cancellation, which means
	// the device is shutting down and the packet would be dropped anyway.
	_ = st.limiter.WaitN(ctx, n)
}

// rateLimitWaitCtx returns a context with a generous-but-bounded deadline
// for token-bucket waits in the send path, plus the cancel func the
// caller MUST defer to avoid a context leak. We deliberately don't tie
// this to the device lifecycle: a peer's RoutineSequentialSender exits
// via peer.isRunning checks on the next iteration, and we'd rather have
// a pathological "rate_limit=1" config drop a packet after 60s than
// wedge the sender goroutine forever.
//
// 60s is also large enough that any sensible throttle (>1 kbps) will
// always succeed within budget for typical packet sizes.
func rateLimitWaitCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 60*time.Second)
}

// Static assertion: peerRateState must fit through atomic.Pointer.
var _ = (*atomic.Pointer[peerRateState])(nil)
