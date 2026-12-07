// BytecodeReader：方法字节码的顺序读取器（M05 任务 1，对应书 5.2 节）。
//
// 与 classfile.ClassReader 的区别：class 文件结构是静态布局，读完即止；
// 这里的 Code 是方法字节码，PC 由解释器驱动、会被分支指令改写，
// 所以 PC 作为可变字段暴露，而不是私有游标。
//
// 大端、有符号语义齐全（bipush 读 int8、sipush 读 int16）；
// 每次读取后 PC 前进对应字节数——解释器靠 reader.PC 推进 NextPC；
// 越界读取依赖切片 panic——code 来自已校验的 Code 属性，越界即 bug。
package base

// BytecodeReader 是方法字节码读取器。
type BytecodeReader struct {
	Code []byte
	PC   int
}

// Reset 定位到 code 的 pc 处（解释器每轮取指前调用）。
func (reader *BytecodeReader) Reset(code []byte, pc int) {
	reader.Code = code
	reader.PC = pc
}

// ReadInt8 读取 1 字节有符号数（bipush 用）。
func (reader *BytecodeReader) ReadInt8() int8 {
	val := int8(reader.Code[reader.PC])
	reader.PC++
	return val
}

// ReadUint8 读取 1 字节无符号数（索引类操作数用）。
func (reader *BytecodeReader) ReadUint8() uint8 {
	val := reader.Code[reader.PC]
	reader.PC++
	return val
}

// ReadInt16 读取 2 字节大端有符号数（sipush / 分支偏移用）。
// 先按 uint16 组装再收窄成 int16，保证高位字节的符号语义正确。
func (reader *BytecodeReader) ReadInt16() int16 {
	val := int16(uint16(reader.Code[reader.PC])<<8 | uint16(reader.Code[reader.PC+1]))
	reader.PC += 2
	return val
}

// ReadUint16 读取 2 字节大端无符号数（ldc_w 等索引用，M06）。
func (reader *BytecodeReader) ReadUint16() uint16 {
	val := uint16(reader.Code[reader.PC])<<8 | uint16(reader.Code[reader.PC+1])
	reader.PC += 2
	return val
}

// ReadInt32 读取 4 字节大端有符号数（switch 的 default/low/high/偏移表用）。
func (reader *BytecodeReader) ReadInt32() int32 {
	val := int32(uint32(reader.Code[reader.PC])<<24 |
		uint32(reader.Code[reader.PC+1])<<16 |
		uint32(reader.Code[reader.PC+2])<<8 |
		uint32(reader.Code[reader.PC+3]))
	reader.PC += 4
	return val
}

// ReadInt32s 连续读取 n 个 int32（tableswitch 的匹配表）。
func (reader *BytecodeReader) ReadInt32s(n uint32) []int32 {
	vals := make([]int32, n)
	for i := range vals {
		vals[i] = reader.ReadInt32()
	}
	return vals
}

// ReadInt64 读取 8 字节大端有符号数（ldc2_w 用，M06）。
// 按 uint64 组装再收窄：中途用 int64 移位会把高字节符号位搅进低字节。
func (reader *BytecodeReader) ReadInt64() int64 {
	var val uint64
	for i := 0; i < 8; i++ {
		val = val<<8 | uint64(reader.Code[reader.PC+i])
	}
	reader.PC += 8
	return int64(val)
}
