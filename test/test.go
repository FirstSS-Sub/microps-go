package main

import (
	"os"
	"os/signal"

	"microps-go/net"
	"microps-go/util"
)

var sigCh = make(chan os.Signal, 1)

func setup() error {
	signal.Notify(sigCh, os.Interrupt)
	util.Infof("setup protocol stack...")
	if err := net.Init(); err != nil {
		util.Errorf("net.Init() failure: %v", err)
		return err
	}
	if err := net.Run(); err != nil {
		util.Errorf("net.Run() failure: %v", err)
		return err
	}

	return nil
}

func appMain() {
	util.Debugf("press Ctrl+C to terminate")
	<-sigCh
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
