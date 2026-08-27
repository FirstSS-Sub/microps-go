package net

import "microps-go/util"

func Init() error {
	util.Infof("initialize...")
	util.Infof("success")
	return nil
}

func Run() error {
	util.Infof("startup...")
	util.Infof("success")
	return nil
}

func Shutdown() error {
	util.Infof("shutting down...")
	util.Infof("success")
	return nil
}
