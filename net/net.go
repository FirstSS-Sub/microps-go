package net

import "microps-go/util"

func Init() error {
	util.Infof("initialize...")
	util.Infof("success")
	return nil
}

func Run() error {
	util.Infof("startup...")
	for _, dev := range devices {
		dev.open()
	}
	util.Infof("success")
	return nil
}

func Shutdown() error {
	util.Infof("shutting down...")
	for _, dev := range devices {
		dev.close()
	}
	util.Infof("success")
	return nil
}
