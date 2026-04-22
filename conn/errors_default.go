//go:build !linux

/* SPDX-License-Identifier: MIT
 *
 * Copyright © 2026 Potok VPN. All rights reserved.
 */

package conn

func errShouldDisableUDPGSO(_ error) bool {
	return false
}
