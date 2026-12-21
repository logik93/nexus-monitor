package main

import (
	"fmt"
	"github.com/yusufpapurcu/wmi"
)

func localTemperature() int {
	var rows []struct {
		Name       string
		Identifier string
		Value      float32
	}
	if wmi.QueryNamespace("SELECT Name, Identifier, Value FROM Sensor WHERE SensorType='Temperature' AND Name='CPU Package'", &rows, `root\LibreHardwareMonitor`) != nil {
		return -1
	}
	for _, r := range rows {
		if v := (sensor{Text: r.Name, SensorId: r.Identifier, Value: fmt.Sprint(r.Value)}).temperature(); v >= 0 {
			return v
		}
	}
	return -1
}
