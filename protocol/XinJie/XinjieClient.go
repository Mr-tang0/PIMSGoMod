/*
 * @Author: tang
 * @Date: 2026-08-24
 * @Description: 信捷PLC Modbus通信客户端，实现与PLC的Modbus TCP通信
 */
package XinJie

import (
	"encoding/binary"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/goburrow/modbus"
)

// XinjieClient 信捷PLC客户端
type XinjieClient struct {
	handler *modbus.TCPClientHandler
	client  modbus.Client
	address string
	mu      sync.Mutex
}

// NewXinjieClient 创建信捷PLC客户端实例
func NewXinjieClient(Type string) *XinjieClient {
	return &XinjieClient{}
}

// OpenTCP 连接到指定 IP 和 端口 (默认 502)
func (x *XinjieClient) OpenTCP(address string, slaveID byte) error {
	x.mu.Lock()
	defer x.mu.Unlock()

	if x.handler != nil {
		x.handler.Close()
	}

	//如果address没有:502，就添加
	if !strings.HasSuffix(address, ":502") {
		address += ":502"
	}

	x.handler = modbus.NewTCPClientHandler(address)
	x.handler.Timeout = 1 * time.Second
	x.handler.SlaveId = slaveID

	err := x.handler.Connect()
	if err != nil {
		return err
	}

	x.client = modbus.NewClient(x.handler)
	x.address = address
	return nil
}

// Close 关闭连接
func (x *XinjieClient) Close() {
	if x.handler != nil {
		x.handler.Close()
	}
}

// ReadCoil 读取单个线圈 (功能码 02 - 离散输入) 或 (功能码 01 - 线圈状态)
func (x *XinjieClient) ReadCoil(address uint16, isInput bool) (bool, error) {
	if x.client == nil {
		return false, fmt.Errorf("客户端未初始化")
	}
	x.mu.Lock()
	defer x.mu.Unlock()

	var results []byte
	var err error

	if isInput {
		// 功能码 02: 读取离散输入
		results, err = x.client.ReadDiscreteInputs(address, 1)
	} else {
		// 功能码 01: 读取线圈状态
		results, err = x.client.ReadCoils(address, 1)
	}

	if err != nil {
		return false, err
	}

	return (results[0] & 0x01) == 1, nil
}

// ReadCoils 读取多个线圈
func (x *XinjieClient) ReadCoils(address uint16, count uint16, isInput bool) ([]bool, error) {
	if x.client == nil {
		return nil, fmt.Errorf("客户端未初始化")
	}
	x.mu.Lock()
	defer x.mu.Unlock()

	var results []byte
	var err error

	if isInput {
		results, err = x.client.ReadDiscreteInputs(address, count)
	} else {
		results, err = x.client.ReadCoils(address, count)
	}

	if err != nil {
		return nil, err
	}

	coils := make([]bool, count)
	for i := uint16(0); i < count; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		res := (results[byteIndex] >> bitIndex) & 0x01
		coils[i] = (res == 1)
	}

	return coils, nil
}

// WriteCoil 写入单个线圈 (功能码 05)
func (x *XinjieClient) WriteCoil(address uint16, value bool) error {
	if x.client == nil {
		return fmt.Errorf("客户端未初始化")
	}
	x.mu.Lock()
	defer x.mu.Unlock()

	var coilValue uint16
	if value {
		coilValue = 0xFF00
	} else {
		coilValue = 0x0000
	}

	_, err := x.client.WriteSingleCoil(address, coilValue)
	return err
}

// WriteCoils 写入多个线圈 (功能码 15)
func (x *XinjieClient) WriteCoils(address uint16, values []bool) error {
	if x.client == nil {
		return fmt.Errorf("客户端未初始化")
	}

	count := uint16(len(values))
	byteCount := (count + 7) / 8
	payload := make([]byte, byteCount)

	for i, v := range values {
		if v {
			payload[i/8] |= (1 << (uint(i) % 8))
		}
	}

	x.mu.Lock()
	defer x.mu.Unlock()

	_, err := x.client.WriteMultipleCoils(address, count, payload)
	return err
}

// ==================== 寄存器读写 (Register) ====================

// readRegister 读取单个寄存器并按指定类型解析
func (x *XinjieClient) ReadRegister(address uint16, dataType DataType, isHiSpeed bool) (interface{}, error) {
	var regCount uint16
	switch dataType {
	case Int16, UInt16:
		regCount = 1
	case Int32, UInt32, Float32:
		regCount = 2
	case Int64, UInt64, Float64:
		regCount = 4
	default:
		return nil, fmt.Errorf("不支持的数据类型")
	}

	data, err := x._readRegisters(address, regCount)

	if err != nil {
		return nil, err
	}

	return parseData(data, dataType, isHiSpeed)
}

// readRegisters 读取多个寄存器并按指定类型解析
func (x *XinjieClient) ReadRegisters(address uint16, count uint16, dataType DataType, isHiSpeed bool) ([]interface{}, error) {
	var regCountPerValue uint16
	switch dataType {
	case Int16, UInt16:
		regCountPerValue = 1
	case Int32, UInt32, Float32:
		regCountPerValue = 2
	case Int64, UInt64, Float64:
		regCountPerValue = 4
	default:
		return nil, fmt.Errorf("不支持的数据类型")
	}

	data, err := x._readRegisters(address, count*regCountPerValue)

	if err != nil {
		return nil, err
	}

	results := make([]interface{}, count)
	for i := uint16(0); i < count; i++ {
		startIdx := i * regCountPerValue * 2
		endIdx := startIdx + regCountPerValue*2
		if endIdx > uint16(len(data)) {
			break
		}
		results[i], _ = parseData(data[startIdx:endIdx], dataType, isHiSpeed)
	}

	return results, nil
}

// ReadSingleRegister 读取单个保持寄存器 (功能码 03)
func (x *XinjieClient) _readRegister(address uint16) (uint16, error) {
	if x.client == nil {
		return 0, fmt.Errorf("客户端未初始化")
	}
	x.mu.Lock()
	defer x.mu.Unlock()

	results, err := x.client.ReadHoldingRegisters(address, 1)
	if err != nil {
		return 0, err
	}

	return binary.BigEndian.Uint16(results), nil
}

// ReadRegisters 读取多个保持寄存器 (功能码 03)
func (x *XinjieClient) _readRegisters(address uint16, quantity uint16) ([]byte, error) {
	if x.client == nil {
		return nil, fmt.Errorf("客户端未初始化")
	}
	x.mu.Lock()
	defer x.mu.Unlock()

	return x.client.ReadHoldingRegisters(address, quantity)
}

// writeRegister 写入单个寄存器
func (x *XinjieClient) WriteRegister(address uint16, value interface{}, dataType DataType, isHiSpeed bool) error {
	data, err := encodeData(value, dataType, isHiSpeed)
	if err != nil {
		return err
	}

	regCount := uint16(len(data)) / 2
	if regCount == 1 {
		return x._writeRegister(address, data)
	}
	return x._writeRegisters(address, data)
}

// writeRegisters 写入多个寄存器
func (x *XinjieClient) WriteRegisters(address uint16, values []interface{}, dataType DataType, isHiSpeed bool) error {
	var regCountPerValue uint16
	switch dataType {
	case Int16, UInt16:
		regCountPerValue = 1
	case Int32, UInt32, Float32:
		regCountPerValue = 2
	case Int64, UInt64, Float64:
		regCountPerValue = 4
	default:
		return fmt.Errorf("不支持的数据类型")
	}

	totalBytes := uint16(len(values)) * regCountPerValue * 2
	data := make([]byte, totalBytes)

	for i, v := range values {
		encoded, err := encodeData(v, dataType, isHiSpeed)
		if err != nil {
			return err
		}
		copy(data[i*int(regCountPerValue)*2:], encoded)
	}

	return x._writeRegisters(address, data)
}

// WriteSingleRegister 写入单个保持寄存器 (功能码 06)
func (x *XinjieClient) _writeRegister(address uint16, data []byte) error {
	if x.client == nil {
		return fmt.Errorf("客户端未初始化")
	}
	if len(data) < 2 {
		return fmt.Errorf("数据长度不足")
	}
	x.mu.Lock()
	defer x.mu.Unlock()

	value := binary.BigEndian.Uint16(data)
	_, err := x.client.WriteSingleRegister(address, value)

	return err
}

// WriteMultipleRegisters 写入多个保持寄存器 (功能码 16)
func (x *XinjieClient) _writeRegisters(address uint16, values []byte) error {
	if x.client == nil {
		return fmt.Errorf("客户端未初始化")
	}
	x.mu.Lock()
	defer x.mu.Unlock()

	quantity := uint16(len(values)) / 2

	_, err := x.client.WriteMultipleRegisters(address, quantity, values)
	return err
}
