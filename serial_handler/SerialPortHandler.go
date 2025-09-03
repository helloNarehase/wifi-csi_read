package serial_handler

import (
	"fmt"
	"log"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

// ListAvailablePorts는 사용 가능한 시리얼 포트 목록을 찾아 반환합니다.
func ListAvailablePorts() ([]string, error) {
	ports, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}
	if len(ports) == 0 {
		return nil, fmt.Errorf("사용 가능한 시리얼 포트를 찾을 수 없습니다.")
	}

	var portNames []string
	for _, port := range ports {
		// USB를 통한 시리얼 장치만 필터링하여 보여줍니다.
		if port.IsUSB {
			portNames = append(portNames, port.Name)
		}
	}

	if len(portNames) == 0 {
		return nil, fmt.Errorf("사용 가능한 USB 시리얼 포트를 찾을 수 없습니다.")
	}

	return portNames, nil
}

// OpenPort는 지정된 포트 이름과 Baud Rate로 시리얼 포트를 엽니다.
func OpenPort(portName string, baudRate int) (serial.Port, error) {
	mode := &serial.Mode{
		BaudRate: baudRate,
	}

	port, err := serial.Open(portName, mode)
	if err != nil {
		log.Printf("시리얼 포트 여는 중 오류 발생 ('%s'): %v", portName, err)
		return nil, err
	}

	log.Printf("시리얼 포트 '%s'를 %d Baud Rate로 열었습니다.", portName, baudRate)
	return port, nil
}
