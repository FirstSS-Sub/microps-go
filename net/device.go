package net

import (
	"fmt"

	"microps-go/util"
)

const (
	DeviceTypeDummy    uint16 = 0x0000
	DeviceTypeLoopback uint16 = 0x0001
	DeviceTypeEthernet uint16 = 0x0002
)

const (
	DeviceFlagUp        uint16 = 0x0001
	DeviceFlagLoopback  uint16 = 0x0010
	DeviceFlagBroadcast uint16 = 0x0020
	DeviceFlagP2P       uint16 = 0x0040
	DeviceFlagNeedARP   uint16 = 0x0100
)

// Device ネットワークデバイス1つに対して1個割り当てられる
type Device struct {
	Index     int
	Name      string
	Type      uint16
	MTU       uint16
	Flags     uint16
	HeaderLen uint16
	Addr      []byte
	Broadcast []byte
}

var devices []*Device

func (d *Device) IsUp() bool {
	return d.Flags&DeviceFlagUp != 0
}

func (d *Device) State() string {
	if d.IsUp() {
		return "UP"
	}
	return "DOWN"
}

// RegisterDevice ネットワークデバイスをプロトコルスタックに登録する
func RegisterDevice(dev *Device) error {
	dev.Index = len(devices)
	dev.Name = fmt.Sprintf("net%d", dev.Index)
	devices = append(devices, dev)
	util.Infof("success, dev=%s, type=0x%04x", dev.Name, dev.Type)

	return nil
}

// open ネットワークデバイスを起動させる
func (d *Device) open() error {
	util.Infof("dev=%s", d.Name)
	if d.IsUp() {
		util.Errorf("already opened, dev=%s", d.Name)
		return fmt.Errorf("already opened: %s", d.Name)
	}

	// DeviceFlagUp との論理和を取り、d.Flags の1ビット目に稼働中フラグを立てる
	d.Flags |= DeviceFlagUp

	return nil
}

// close ネットワークデバイスを停止させる
func (d *Device) close() error {
	util.Infof("dev=%s", d.Name)
	if !d.IsUp() {
		util.Errorf("not opened, dev=%s", d.Name)
		return fmt.Errorf("not opened: %s", d.Name)
	}

	// DeviceFlagUp のビット反転である ~DeviceFlagUp との論理積を &= ~DeviceFlagUp として取るのと同じ
	d.Flags &^= DeviceFlagUp

	return nil
}

// Output ネットワークデバイスからデータを送信する
func (d *Device) Output(typ uint16, data []byte, dst []byte) error {
	util.Debugf("dev=%s, type=0x%04x, len=%d", d.Name, typ, len(data))
	util.Debugdump(data)
	if !d.IsUp() {
		util.Errorf("not opened, dev=%s", d.Name)
		return fmt.Errorf("not opened: %s", d.Name)
	}
	if int(d.MTU) < len(data) {
		util.Errorf("too long, dev=%s, mtu=%d, len=%d", d.Name, d.MTU, len(data))
		return fmt.Errorf("too long: mtu=%d, len=%d", d.MTU, len(data))
	}

	return nil
}
