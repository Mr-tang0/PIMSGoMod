package XinJie

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// DataType 定义数据类型枚举
type DataType int

const (
	// Int16 单字整数 (16位)
	Int16 DataType = iota
	// UInt16 单字无符号整数 (16位)
	UInt16
	// Int32 双字整数 (32位)
	Int32
	// UInt32 双字无符号整数 (32位)
	UInt32
	// Int64 四字整数 (64位)
	Int64
	// UInt64 四字无符号整数 (64位)
	UInt64
	// Float32 单精度浮点数 (32位)
	Float32
	// Float64 双精度浮点数 (64位)
	Float64
)

// ==================== Coils (1Bit) ====================

func M(address uint16) uint16 {
	return address
}

// X 输入继电器线圈 (八进制分段)
// X0-X77 -> 0x5000-0x503F
// X10000-X11777 -> 0x5100-0x54FF
// X20000-X20177 -> 0x58D0-0x594F
// X30000-X30077 -> 0x5BF0-0x5C2F
func X(address uint16) uint16 {
	// X 是八进制计数，地址不能包含 8 或 9
	s := strconv.Itoa(int(address))
	if strings.Contains(s, "8") || strings.Contains(s, "9") {
		return 0
	}
	// 将八进制标签转换为实际十进制值
	decimalVal, err := strconv.ParseUint(s, 8, 32)
	if err != nil {
		return 0
	}
	switch {
	case address >= 30000: // X30000-X30077
		return uint16(decimalVal) - 12288 + 0x5BF0 // 12288 = 八进制 30000
	case address >= 20000: // X20000-X20177
		return uint16(decimalVal) - 8192 + 0x58D0 // 8192 = 八进制 20000
	case address >= 10000: // X10000-X11777
		return uint16(decimalVal) - 4096 + 0x5100 // 4096 = 八进制 10000
	default: // X0-X77
		return uint16(decimalVal) + 0x5000
	}
}

// Y 输出继电器线圈 (八进制分段)
// Y0-Y77 -> 0x6000-0x603F
// Y10000-Y11777 -> 0x6100-0x64FF
// Y20000-Y20177 -> 0x68D0-0x694F
// Y30000-Y30077 -> 0x6BF0-0x6C2F
func Y(address uint16) uint16 {
	// Y 是八进制计数，地址不能包含 8 或 9
	s := strconv.Itoa(int(address))
	if strings.Contains(s, "8") || strings.Contains(s, "9") {
		return 0
	}
	// 将八进制标签转换为实际十进制值
	decimalVal, err := strconv.ParseUint(s, 8, 32)
	if err != nil {
		return 0
	}
	switch {
	case address >= 30000: // Y30000-Y30077
		return uint16(decimalVal) - 12288 + 0x6BF0 // 12288 = 八进制 30000
	case address >= 20000: // Y20000-Y20177
		return uint16(decimalVal) - 8192 + 0x68D0 // 8192 = 八进制 20000
	case address >= 10000: // Y10000-Y11777
		return uint16(decimalVal) - 4096 + 0x6100 // 4096 = 八进制 10000
	default: // Y0-Y77
		return uint16(decimalVal) + 0x6000
	}
}

func S(address uint16) uint16 {
	return address + 0x7000
}

func SM(address uint16) uint16 {
	return address + 0x9000
}

func T(address uint16) uint16 {
	return address + 0xA000
}

func C(address uint16) uint16 {
	return address + 0xB000
}

func ET(address uint16) uint16 {
	return address + 0xC000
}

// SEM 特殊辅助继电器线圈 SEM0-SEM127 -> 0xC080-0xC0FF
func SEM(address uint16) uint16 {
	return address + 0xC080
}

// HM 高速辅助继电器线圈 HM0-HM6143 -> 0xC100-0xD8FF
func HM(address uint16) uint16 {
	return address + 0xC100
}

// HS 高速特殊辅助继电器线圈 HS0-HS999 -> 0xD900-0xDCEF
func HS(address uint16) uint16 {
	return address + 0xD900
}

// HT 高速定时器线圈 HT0-HT1023 -> 0xE100-0xE4FF
func HT(address uint16) uint16 {
	return address + 0xE100
}

// HC 高速计数器线圈 HC0-HC1023 -> 0xE500-0xE8FF
func HC(address uint16) uint16 {
	return address + 0xE500
}

// HSC 高速计数器线圈 HSC0-HSC39 -> 0xE900-0xE927
func HSC(address uint16) uint16 {
	return address + 0xE900
}

// ==================== Hold Registers (16Bit) ====================

// D 数据寄存器 D0-D20479 -> 0x0000-0x4FFF
func D(address uint16) uint16 {
	return address
}

// ID 输入寄存器 (十进制分段)
// ID0-ID99 -> 0x5000-0x5063
// ID10000-ID11599 -> 0x5100-0x573F
// ID20000-ID20199 -> 0x58D0-0x5997
// ID30000-ID30099 -> 0x5BF0-0x5C53
func ID(address uint16) uint16 {
	switch {
	case address >= 30000:
		return (address - 30000) + 0x5BF0
	case address >= 20000:
		return (address - 20000) + 0x58D0
	case address >= 10000:
		return (address - 10000) + 0x5100
	default:
		return address + 0x5000
	}
}

// QD 输出寄存器 (十进制分段)
// QD0-QD99 -> 0x6000-0x6063
// QD10000-QD11599 -> 0x6100-0x673F
// QD20000-QD20199 -> 0x68D0-0x6997
// QD30000-QD30099 -> 0x6BF0-0x6C53
func QD(address uint16) uint16 {
	switch {
	case address >= 30000:
		return (address - 30000) + 0x6BF0
	case address >= 20000:
		return (address - 20000) + 0x68D0
	case address >= 10000:
		return (address - 10000) + 0x6100
	default:
		return address + 0x6000
	}
}

// SD 系统数据寄存器 SD0-SD4095 -> 0x7000-0x7FFF
func SD(address uint16) uint16 {
	return address + 0x7000
}

// TD 定时器寄存器 TD0-TD4095 -> 0x8000-0x8FFF
func TD(address uint16) uint16 {
	return address + 0x8000
}

// CD 计数器寄存器 CD0-CD4095 -> 0x9000-0x9FFF
func CD(address uint16) uint16 {
	return address + 0x9000
}

// ETD 外部定时器寄存器 ETD0-ETD39 -> 0xA000-0xA027
func ETD(address uint16) uint16 {
	return address + 0xA000
}

// HD 高速数据寄存器 HD0-HD6143 -> 0xA080-0xB87F
func HD(address uint16) uint16 {
	return address + 0xA080
}

// HSD 高速系统数据寄存器 HSD0-HSD1023 -> 0xB880-0xBC7F
func HSD(address uint16) uint16 {
	return address + 0xB880
}

// HTD 高速定时器寄存器 HTD0-HTD1023 -> 0xBC80-0xC07F
func HTD(address uint16) uint16 {
	return address + 0xBC80
}

// HCD 高速计数器寄存器 HCD0-HCD1023 -> 0xC080-0xC47F
func HCD(address uint16) uint16 {
	return address + 0xC080
}

// HSCD 高速计数器寄存器 HSCD0-HSCD39 -> 0xC480-0xC4A7
func HSCD(address uint16) uint16 {
	return address + 0xC480
}

// FD Flash数据寄存器 FD0-FD8191 -> 0xC4C0-0xE4BF
func FD(address uint16) uint16 {
	return address + 0xC4C0
}

// SFD 系统Flash数据寄存器 SFD0-SFD4095 -> 0xE4C0-0xF4BF
func SFD(address uint16) uint16 {
	return address + 0xE4C0
}

// FS 文件系统寄存器 FS0-FS47 -> 0xF4C0-0xF4EF
func FS(address uint16) uint16 {
	return address + 0xF4C0
}

// parseData 解析原始数据为指定类型
func parseData(data []byte, dataType DataType, isHiSpeed bool) (interface{}, error) {
	switch dataType {
	case Int16:
		return int16(binary.BigEndian.Uint16(data)), nil
	case UInt16:
		return binary.BigEndian.Uint16(data), nil
	case Int32:
		if isHiSpeed {
			// 高速寄存器: 低字在前，高字在后
			low := binary.BigEndian.Uint16(data[0:2])
			high := binary.BigEndian.Uint16(data[2:4])
			return int32(uint32(high)<<16 | uint32(low)), nil
		}
		return int32(binary.BigEndian.Uint32(data)), nil
	case UInt32:
		if isHiSpeed {
			low := binary.BigEndian.Uint16(data[0:2])
			high := binary.BigEndian.Uint16(data[2:4])
			return uint32(high)<<16 | uint32(low), nil
		}
		return binary.BigEndian.Uint32(data), nil
	case Int64:
		if isHiSpeed {
			w0 := binary.BigEndian.Uint16(data[0:2])
			w1 := binary.BigEndian.Uint16(data[2:4])
			w2 := binary.BigEndian.Uint16(data[4:6])
			w3 := binary.BigEndian.Uint16(data[6:8])
			return int64(uint64(w3)<<48 | uint64(w2)<<32 | uint64(w1)<<16 | uint64(w0)), nil
		}
		return int64(binary.BigEndian.Uint64(data)), nil
	case UInt64:
		if isHiSpeed {
			w0 := binary.BigEndian.Uint16(data[0:2])
			w1 := binary.BigEndian.Uint16(data[2:4])
			w2 := binary.BigEndian.Uint16(data[4:6])
			w3 := binary.BigEndian.Uint16(data[6:8])
			return uint64(w3)<<48 | uint64(w2)<<32 | uint64(w1)<<16 | uint64(w0), nil
		}
		return binary.BigEndian.Uint64(data), nil
	case Float32:
		// 信捷PLC统一使用低字在前，高字在后
		low := binary.BigEndian.Uint16(data[0:2])
		high := binary.BigEndian.Uint16(data[2:4])
		bits := uint32(high)<<16 | uint32(low)
		return math.Float32frombits(bits), nil
	case Float64:
		if isHiSpeed {
			w0 := binary.BigEndian.Uint16(data[0:2])
			w1 := binary.BigEndian.Uint16(data[2:4])
			w2 := binary.BigEndian.Uint16(data[4:6])
			w3 := binary.BigEndian.Uint16(data[6:8])
			bits := uint64(w3)<<48 | uint64(w2)<<32 | uint64(w1)<<16 | uint64(w0)
			return math.Float64frombits(bits), nil
		}
		return math.Float64frombits(binary.BigEndian.Uint64(data)), nil
	default:
		return nil, fmt.Errorf("不支持的数据类型")
	}
}

// encodeData 将值编码为字节数组
func encodeData(value interface{}, dataType DataType, isHiSpeed bool) ([]byte, error) {
	switch dataType {
	case Int16:
		v, ok := value.(int16)
		if !ok {
			return nil, fmt.Errorf("类型不匹配，期望 int16")
		}
		data := make([]byte, 2)
		binary.BigEndian.PutUint16(data, uint16(v))
		return data, nil
	case UInt16:
		v, ok := value.(uint16)
		if !ok {
			return nil, fmt.Errorf("类型不匹配，期望 uint16")
		}
		data := make([]byte, 2)
		binary.BigEndian.PutUint16(data, v)
		return data, nil
	case Int32:
		v, ok := value.(int32)
		if !ok {
			return nil, fmt.Errorf("类型不匹配，期望 int32")
		}
		data := make([]byte, 4)
		if isHiSpeed {
			// 低字在前，高字在后
			low := uint16(v & 0xFFFF)
			high := uint16(v >> 16)
			binary.BigEndian.PutUint16(data[0:2], low)
			binary.BigEndian.PutUint16(data[2:4], high)
		} else {
			binary.BigEndian.PutUint32(data, uint32(v))
		}
		return data, nil
	case UInt32:
		v, ok := value.(uint32)
		if !ok {
			return nil, fmt.Errorf("类型不匹配，期望 uint32")
		}
		data := make([]byte, 4)
		if isHiSpeed {
			low := uint16(v & 0xFFFF)
			high := uint16(v >> 16)
			binary.BigEndian.PutUint16(data[0:2], low)
			binary.BigEndian.PutUint16(data[2:4], high)
		} else {
			binary.BigEndian.PutUint32(data, v)
		}
		return data, nil
	case Int64:
		v, ok := value.(int64)
		if !ok {
			return nil, fmt.Errorf("类型不匹配，期望 int64")
		}
		data := make([]byte, 8)
		if isHiSpeed {
			w0 := uint16(v & 0xFFFF)
			w1 := uint16((v >> 16) & 0xFFFF)
			w2 := uint16((v >> 32) & 0xFFFF)
			w3 := uint16((v >> 48) & 0xFFFF)
			binary.BigEndian.PutUint16(data[0:2], w0)
			binary.BigEndian.PutUint16(data[2:4], w1)
			binary.BigEndian.PutUint16(data[4:6], w2)
			binary.BigEndian.PutUint16(data[6:8], w3)
		} else {
			binary.BigEndian.PutUint64(data, uint64(v))
		}
		return data, nil
	case UInt64:
		v, ok := value.(uint64)
		if !ok {
			return nil, fmt.Errorf("类型不匹配，期望 uint64")
		}
		data := make([]byte, 8)
		if isHiSpeed {
			w0 := uint16(v & 0xFFFF)
			w1 := uint16((v >> 16) & 0xFFFF)
			w2 := uint16((v >> 32) & 0xFFFF)
			w3 := uint16((v >> 48) & 0xFFFF)
			binary.BigEndian.PutUint16(data[0:2], w0)
			binary.BigEndian.PutUint16(data[2:4], w1)
			binary.BigEndian.PutUint16(data[4:6], w2)
			binary.BigEndian.PutUint16(data[6:8], w3)
		} else {
			binary.BigEndian.PutUint64(data, v)
		}
		return data, nil
	case Float32:
		v, ok := value.(float32)
		if !ok {
			return nil, fmt.Errorf("类型不匹配，期望 float32")
		}
		bits := math.Float32bits(v)
		data := make([]byte, 4)
		// 信捷PLC统一使用低字在前，高字在后
		low := uint16(bits & 0xFFFF)
		high := uint16(bits >> 16)
		binary.BigEndian.PutUint16(data[0:2], low)
		binary.BigEndian.PutUint16(data[2:4], high)
		return data, nil
	case Float64:
		v, ok := value.(float64)
		if !ok {
			return nil, fmt.Errorf("类型不匹配，期望 float64")
		}
		bits := math.Float64bits(v)
		data := make([]byte, 8)
		if isHiSpeed {
			w0 := uint16(bits & 0xFFFF)
			w1 := uint16((bits >> 16) & 0xFFFF)
			w2 := uint16((bits >> 32) & 0xFFFF)
			w3 := uint16((bits >> 48) & 0xFFFF)
			binary.BigEndian.PutUint16(data[0:2], w0)
			binary.BigEndian.PutUint16(data[2:4], w1)
			binary.BigEndian.PutUint16(data[4:6], w2)
			binary.BigEndian.PutUint16(data[6:8], w3)
		} else {
			binary.BigEndian.PutUint64(data, bits)
		}
		return data, nil
	default:
		return nil, fmt.Errorf("不支持的数据类型")
	}
}
