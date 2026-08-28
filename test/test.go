package main

import (
	"os"
	"os/signal"
	"time"

	"microps-go/net"
	"microps-go/util"
)

var sigCh = make(chan os.Signal, 1)

var dev *net.Device

func setup() error {
	signal.Notify(sigCh, os.Interrupt)
	util.Infof("setup protocol stack...")
	if err := net.Init(); err != nil {
		util.Errorf("net.Init() failure: %v", err)
		return err
	}
	d, err := dummyInit()
	if err != nil {
		util.Errorf("dummyInit() failure")
	}
	dev = d
	if err := net.Run(); err != nil {
		util.Errorf("net.Run() failure: %v", err)
		return err
	}

	return nil
}

func appMain() {
	util.Debugf("press Ctrl+C to terminate")
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
loop:
	for {
		if err := dev.Output(0x0800, testData, nil); err != nil {
			util.Errorf("dev.Output() failure")
			break loop
		}
		select {
		case <-sigCh:
			break loop
		case <-ticker.C:
		}
	}
	util.Debugf("terminate")
}

func cleanup() error {
	util.Infof("cleanup protocol stack...")
	if err := net.Shutdown(); err != nil {
		util.Errorf("net.Shutdown() failure: %v", err)
		return err
	}

	return nil
}

func main() {
	if err := setup(); err != nil {
		util.Errorf("setup() failure")
		os.Exit(1)
	}

	appMain()

	if err := cleanup(); err != nil {
		util.Errorf("cleanup failure")
		os.Exit(1)
	}
}

func dummyInit() (*net.Device, error) {
	d := &net.Device{
		Type: net.DeviceTypeDummy,
		MTU:  128,
		// ヘッダもアドレスも持たないので、HeaderLen・Addr・Broadcastはゼロ値のまま
	}
	if err := net.RegisterDevice(d); err != nil {
		util.Errorf("net.RegisterDevice failure: %v", err)
		return nil, err
	}
	util.Infof("success, dev=%s", d.Name)
	return d, nil
}
