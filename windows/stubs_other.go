//go:build !windows

package main

type noopPaster struct{}

func newPlatformPaster() *noopPaster                  { return &noopPaster{} }
func (p *noopPaster) PasteText(string, bool) error    { return nil }
func (p *noopPaster) PressKey(string) error           { return nil }
func acquireSingleInstance() (func(), bool)           { return func() {}, true }
func showAlreadyRunningNotice()                       {}
func showErrorNotice(string)                          {}
func runTrayLoop(string, int, *noopPaster, func())    {}
