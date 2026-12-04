package modbus

import (
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"sync"
	"time"
	"unsafe"

	modbusLib "github.com/goburrow/modbus"
)

var DataMu sync.RWMutex
var Data = make(map[string][]RegisterResult)

func StartPolling(cfg *Config) {
	var handler modbusLib.ClientHandler
	var setSlaveID func(byte)
	var clientMu sync.Mutex

	if cfg.Connection.Mode == "rtu" {
		rtu := cfg.Connection.RTU
		h := modbusLib.NewRTUClientHandler(rtu.Port)
		h.BaudRate = rtu.Baudrate
		h.DataBits = rtu.DataBits
		h.Parity = rtu.Parity
		h.StopBits = rtu.StopBits
		h.Timeout = 1 * time.Second
		h.SlaveId = 1 // default, will be overwritten per task
		if err := h.Connect(); err != nil {
			log.Printf("rtu connect error: %v", err)
		}
		handler = h
		setSlaveID = func(id byte) { h.SlaveId = id }
	} else {
		tcp := cfg.Connection.TCP
		h := modbusLib.NewTCPClientHandler(tcp.Address)
		h.Timeout = 1 * time.Second
		h.SlaveId = 1 // default, will be overwritten per task
		if err := h.Connect(); err != nil {
			log.Printf("tcp connect error: %v", err)
		}
		handler = h
		setSlaveID = func(id byte) { h.SlaveId = id }
	}

	client := modbusLib.NewClient(handler)

	for _, task := range cfg.Tasks {
		t := task
		go runScanTask(t, client, &clientMu, setSlaveID)
	}
}

func runScanTask(task TaskConfig, client modbusLib.Client, mu *sync.Mutex, setSlaveID func(byte)) {
	for {
		mu.Lock()
		setSlaveID(task.SlaveID)
		results, err := readScan(task, client)
		mu.Unlock()

		if err != nil {
			log.Printf("[%s] error: %v", task.Name, err)
		} else {
			DataMu.Lock()
			Data[task.Name] = results
			DataMu.Unlock()
		}
		time.Sleep(time.Duration(task.ScanRate) * time.Millisecond)
	}
}

func readScan(task TaskConfig, client modbusLib.Client) ([]RegisterResult, error) {
	address := task.Address
	if task.BaseAddress == 1 {
		address -= 1
	}

	var raw []byte
	var err error

	switch task.Function {
	case 1:
		raw, err = client.ReadCoils(address, task.Quantity)
	case 2:
		raw, err = client.ReadDiscreteInputs(address, task.Quantity)
	case 3:
		raw, err = client.ReadHoldingRegisters(address, task.Quantity)
	case 4:
		raw, err = client.ReadInputRegisters(address, task.Quantity)
	default:
		return nil, fmt.Errorf("unsupported function: %d", task.Function)
	}

	if err != nil {
		return nil, err
	}

	return parseScanResults(raw, task), nil
}

func parseScanResults(raw []byte, task TaskConfig) []RegisterResult {
	results := []RegisterResult{}
	regSize := 2   // 16-bit
	blockSize := 1 // default 1 register

	if task.Function == 1 || task.Function == 2 {
		return parseBits(raw, task)
	}

	switch task.Type {
	case "float_abcd", "float_badc", "float_cdab", "float_dcba":
		blockSize = 2
	case "signed", "unsigned", "hex", "binary":
		blockSize = 1
	}

	count := len(raw) / (regSize * blockSize)
	for i := 0; i < count; i++ {
		start := i * blockSize * regSize
		block := raw[start : start+blockSize*regSize]
		var value interface{}

		switch task.Type {
		case "float_abcd":
			value = bytesToFloat32(block, [4]int{0, 1, 2, 3})
		case "float_badc":
			value = bytesToFloat32(block, [4]int{1, 0, 3, 2})
		case "float_cdab":
			value = bytesToFloat32(block, [4]int{2, 3, 0, 1})
		case "float_dcba":
			value = bytesToFloat32(block, [4]int{3, 2, 1, 0})
		case "signed":
			value = int16(binary.BigEndian.Uint16(block))
		case "unsigned":
			value = binary.BigEndian.Uint16(block)
		case "hex":
			value = fmt.Sprintf("0x%04X", binary.BigEndian.Uint16(block))
		case "binary":
			value = fmt.Sprintf("%016b", binary.BigEndian.Uint16(block))
		default:
			value = binary.BigEndian.Uint16(block)
		}

		results = append(results, RegisterResult{
			Register: task.Address + uint16(i*blockSize) + uint16(task.BaseAddress),
			Value:    value,
			Type:     task.Type,
		})
	}
	return results
}

func bytesToFloat32(b []byte, order [4]int) float32 {
	if len(b) < 4 {
		return 0
	}
	reordered := []byte{
		b[order[0]], b[order[1]], b[order[2]], b[order[3]],
	}
	u := binary.BigEndian.Uint32(reordered)
	return math.Float32frombits(u)
}

func float32FromBits(u uint32) float32 {
	return *(*float32)(unsafe.Pointer(&u))
}

func parseBits(raw []byte, task TaskConfig) []RegisterResult {
	results := []RegisterResult{}
	totalBits := int(task.Quantity)

	for i := 0; i < totalBits; i++ {
		byteIndex := i / 8
		bitIndex := uint(i % 8)

		if byteIndex >= len(raw) {
			break
		}

		bit := (raw[byteIndex] >> bitIndex) & 0x01

		results = append(results, RegisterResult{
			Register: task.Address + uint16(i) + uint16(task.BaseAddress),
			Value:    bit,
			Type:     "coil",
		})
	}

	return results
}
