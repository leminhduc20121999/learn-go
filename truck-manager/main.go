package main

import (
	"errors"
)

var (
	ErrTruckNotFound      = errors.New("truck not found")
	ErrTruckAlreadyExists = errors.New("truck already exists")
)

type FleetManager interface {
	AddTruck(id string, cargo int) error
	GetTruck(id string) (*Truck, error)
	RemoveTruck(id string) error
	UpdateTruckCargo(id string, cargo int) error
}

type Truck struct {
	ID    string
	Cargo int
}

type truckManager struct {
	trucks map[string]*Truck
}

// Compiler báo lỗi ngay nếu *truckManager thiếu method nào của FleetManager.
var _ FleetManager = (*truckManager)(nil)

func (tm *truckManager) AddTruck(id string, cargo int) error {
	if _, ok := tm.trucks[id]; ok {
		return ErrTruckAlreadyExists
	}

	tm.trucks[id] = &Truck{ID: id, Cargo: cargo}
	return nil
}

func (tm *truckManager) GetTruck(id string) (*Truck, error) {
	truck, ok := tm.trucks[id]
	if !ok {
		return nil, ErrTruckNotFound
	}

	return truck, nil
}

func (tm *truckManager) RemoveTruck(id string) error {
	if _, ok := tm.trucks[id]; !ok {
		return ErrTruckNotFound
	}

	delete(tm.trucks, id)
	return nil
}

func (tm *truckManager) UpdateTruckCargo(id string, cargo int) error {
	truck, ok := tm.trucks[id]
	if !ok {
		return ErrTruckNotFound
	}

	truck.Cargo = cargo
	return nil
}

func NewTruckManager() truckManager {
	return truckManager{
		trucks: make(map[string]*Truck),
	}
}
