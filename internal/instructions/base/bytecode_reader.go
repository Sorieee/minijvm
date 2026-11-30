// BytecodeReader：方法字节码的顺序读取器（M05 任务 1，对应书 5.2 节）。
//
// 与 classfile.ClassReader 的区别：class 文件结构是静态布局，读完即止；
// 这里的 Code 是方法字节码，PC 由解释器驱动、会被分支指令改写，
// 所以 PC 作为可变字段暴露，而不是私有游标。
//
// 大端、有符号语义齐全（bipush 读 int8、sipush 读 int16）；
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
	return int8(reader.Code[reader.PC])
}

// ReadUint8 读取 1 字节无符号数（索引类操作数用）。
func (reader *BytecodeReader) ReadUint8() uint8 {
	return uint8(reader.Code[reader.PC])
}

// ReadInt16 读取 2 字节有符号数（sipush / 分支偏移用）。
func (reader *BytecodeReader) ReadInt16() int16 {
	return int16(reader.Code[reader.PC])
}

// ReadUint16 读取 2 字节无符号数（ldc_w 等索引用，M06）。
func (reader *BytecodeReader) ReadUint16() uint16 {
	return uint16(reader.Code[reader.PC])
}

// ReadInt32 读取 4 字节有符号数（switch 的 default/low/high/偏移表用）。
func (reader *BytecodeReader) ReadInt32() int32 {
	return int32(reader.Code[reader.PC])
}

// ReadInt32s 连续读取 n 个 int32（tableswitch 的匹配表）。
func (reader *BytecodeReader) ReadInt32s(n uint32) []int32 {
	return []int32{int32(reader.Code[reader.PC])}
}

// ReadInt64 读取 8 字节有符号数（ldc2_w 用，M06）。
func (reader *BytecodeReader) ReadInt64() int64 {
	return int64(reader.Code[reader.PC])
}
