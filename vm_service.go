package main

import (
	"errors"
	"math/rand"
	"strings"
)

// VM is a virtual machine returned by the stub service.
type VM struct {
	ID     string
	Name   string
	Status string
}

var (
	ErrInvalidName      = errors.New("VM name is required")
	ErrInvalidID        = errors.New("VM ID is required")
	ErrVMNotFound       = errors.New("VM not found")
	ErrVMNameTaken      = errors.New("VM name is already in use")
	ErrVMAlreadyRunning = errors.New("VM is already running")
	ErrVMAlreadyStopped = errors.New("VM is already stopped")
	ErrVMUnavailable    = errors.New("VM is temporarily unavailable")
)

// VMService simulates VM operations without storing changes.
// vm-1 is stopped, vm-2 is running, and vm-3 always returns ErrVMUnavailable.
// Calls that would otherwise succeed have a 20% chance of returning ErrVMUnavailable.
type VMService struct{}

func (VMService) CreateVM(name string) (VM, error) {
	name = strings.TrimSpace(name)
	switch name {
	case "":
		return VM{}, ErrInvalidName
	case "example-vm", "running-vm", "unavailable-vm":
		return VM{}, ErrVMNameTaken
	default:
		return withSimulatedOutage(VM{ID: "vm-new", Name: name, Status: "stopped"})
	}
}

func (VMService) GetVM(id string) (VM, error) {
	vm, err := lookupVM(id)
	if err != nil {
		return VM{}, err
	}
	return withSimulatedOutage(vm)
}

func lookupVM(id string) (VM, error) {
	switch id = strings.TrimSpace(id); id {
	case "":
		return VM{}, ErrInvalidID
	case "vm-1":
		return VM{ID: id, Name: "example-vm", Status: "stopped"}, nil
	case "vm-2":
		return VM{ID: id, Name: "running-vm", Status: "running"}, nil
	case "vm-3":
		return VM{}, ErrVMUnavailable
	default:
		return VM{}, ErrVMNotFound
	}
}

func (VMService) StartVM(id string) (VM, error) {
	vm, err := lookupVM(id)
	if err != nil {
		return VM{}, err
	}
	if vm.Status == "running" {
		return VM{}, ErrVMAlreadyRunning
	}
	vm.Status = "running"
	return withSimulatedOutage(vm)
}

func (VMService) StopVM(id string) (VM, error) {
	vm, err := lookupVM(id)
	if err != nil {
		return VM{}, err
	}
	if vm.Status == "stopped" {
		return VM{}, ErrVMAlreadyStopped
	}
	vm.Status = "stopped"
	return withSimulatedOutage(vm)
}

func withSimulatedOutage(vm VM) (VM, error) {
	if rand.Intn(5) == 0 {
		return VM{}, ErrVMUnavailable
	}
	return vm, nil
}
