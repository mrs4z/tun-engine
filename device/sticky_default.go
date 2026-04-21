//go:build !linux

package device

import (
	"github.com/potok-vpn/awg-engine/conn"
	"github.com/potok-vpn/awg-engine/rwcancel"
)

func (device *Device) startRouteListener(_ conn.Bind) (*rwcancel.RWCancel, error) {
	return nil, nil
}
