/* SPDX-License-Identifier: MIT
 *
 * Copyright © 2026 Potok VPN. All rights reserved.
 */

package ipc

// Made up sentinel error codes for {js,wasip1}/wasm.
const (
	IpcErrorIO        = 1
	IpcErrorInvalid   = 2
	IpcErrorPortInUse = 3
	IpcErrorUnknown   = 4
	IpcErrorProtocol  = 5
)
