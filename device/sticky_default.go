//go:build !linux

package device

import (
	"github.com/mrs4z/tun-engine/conn"
	"github.com/mrs4z/tun-engine/rwcancel"
)

func (device *Device) startRouteListener(_ conn.Bind) (*rwcancel.RWCancel, error) {
	return nil, nil
}
