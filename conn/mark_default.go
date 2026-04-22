//go:build !linux && !openbsd && !freebsd

/* SPDX-License-Identifier: MIT
 *
 * Copyright © 2026 Potok VPN. All rights reserved.
 */

package conn

func (s *StdNetBind) SetMark(mark uint32) error {
	return nil
}
