package main

import (
	"fmt"
	"time"
)

type Vehicle struct {
	id   string
	info string
	in   time.Time
	out  time.Time
}

type ParkingLot struct {
	id     string
	maxCap int
	curCnt int
}

type ParkingManager struct {
	vehicles   map[string]Vehicle
	parkinglot ParkingLot
}

func ParkingManage() *ParkingManager {
	return &ParkingManager{
		vehicles: make(map[string]Vehicle),
		parkinglot: ParkingLot{
			id:     "P1",
			maxCap: 3,
		},
	}
}

func (pm *ParkingManager) AddVehicle(v Vehicle) (err error) {
	v.in = time.Now()
	if pm.parkinglot.curCnt < pm.parkinglot.maxCap {
		pm.parkinglot.curCnt++
		pm.vehicles[v.id] = v
	} else {
		return fmt.Errorf("fully occupied")
	}
	return nil
}

func (pm *ParkingManager) RemoveVehicle(v Vehicle) {
	pm.parkinglot.curCnt--
	v.out = time.Now()
	pm.vehicles[v.id] = v
}

func main() {
	pm := ParkingManage()
	fmt.Printf("max cap %v", pm.parkinglot.maxCap)
	v := Vehicle{
		id:   "a",
		info: "abcd",
	}
	err := pm.AddVehicle(v)
	if err != nil {
		fmt.Printf("error %v", err)
	}

	v = pm.vehicles["a"]
	pm.RemoveVehicle(v)
	for _, val := range pm.vehicles {
		fmt.Println(val.out)
	}
}
