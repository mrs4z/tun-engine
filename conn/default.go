//go:build !windows

/* SPDX-License-Identifier: MIT
 *
 * Copyright © 2026 Potok VPN. All rights reserved.
 */

package conn

func NewDefaultBind() Bind { return NewStdNetBind() }
