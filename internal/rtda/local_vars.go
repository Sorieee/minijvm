// 局部变量表（M04 任务 2，对应书 4.2 节）。
package rtda

import "math"

// LocalVars 是按 maxLocals 分配的槽数组（来自 classfile.CodeAttribute）。
//
// 槽位与方法体字节码的局部变量编号一一对应：方法参数从槽 0 开始排布
// （实例方法槽 0 是 this，M06 接入后可见）。字节码已通过校验，类型与
// 槽位必然匹配，所以这里不做类型检查；索引越界依赖切片天然 panic
// （约定见包 doc）。
type LocalVars []Slot

// NewLocalVars 按 maxLocals 分配局部变量表。
func NewLocalVars(maxLocals uint16) LocalVars {
	return make([]Slot, maxLocals)
}

// ---- int / float：单槽 ----

// SetInt 写入一个 int（单槽）。
func (lv LocalVars) SetInt(index uint, val int32) {
	lv[index] = Slot{Num: val}
}

// GetInt 读取一个 int（单槽）。
func (lv LocalVars) GetInt(index uint) int32 {
	return lv[index].Num
}

// SetFloat 写入一个 float：按 math.Float32bits 位模式存进槽里。
func (lv LocalVars) SetFloat(index uint, val float32) {
	lv[index] = Slot{Num: int32(math.Float32bits(val))}
}

// GetFloat 读取一个 float：按位模式还原。
func (lv LocalVars) GetFloat(index uint) float32 {
	return math.Float32frombits(uint32(lv[index].Num))
}

// ---- long / double：占 index、index+1 两槽 ----

// SetLong 写入一个 long：低 32 位进槽 index，高 32 位进槽 index+1。
// int32(val) 是按位截断取低 32 位（不要用位运算"清理"，会破坏位模式）。
func (lv LocalVars) SetLong(index uint, val int64) {
	lv[index] = Slot{Num: int32(val)}
	lv[index+1] = Slot{Num: int32(val >> 32)}
}

// GetLong 读取一个 long：两槽拼回 64 位。
// 先转 uint32 断掉符号扩展——int32 直接转 int64 会把负数高位污染成全 1。
func (lv LocalVars) GetLong(index uint) int64 {
	low := int64(uint32(lv[index].Num))
	high := int64(uint32(lv[index+1].Num))
	return low | high<<32
}

// SetDouble 写入一个 double：math.Float64bits 拆两槽。
func (lv LocalVars) SetDouble(index uint, val float64) {
	doubleval := math.Float64bits(val)
	lv[index] = Slot{Num: int32(doubleval)}
	lv[index+1] = Slot{Num: int32(doubleval >> 32)}
}

// GetDouble 读取一个 double：两槽位模式拼回。
// 与 GetLong 同理，先转 uint32 断掉符号扩展。
func (lv LocalVars) GetDouble(index uint) float64 {
	low := uint64(uint32(lv[index].Num))
	high := uint64(uint32(lv[index+1].Num))
	return math.Float64frombits(low | high<<32)
}

// ---- ref：单槽 ----

// SetRef 写入一个引用（可为 nil，对应 aconst_null）。
func (lv LocalVars) SetRef(index uint, ref *Object) {
	lv[index] = Slot{Ref: ref}
}

// GetRef 读取一个引用（可能为 nil）。
func (lv LocalVars) GetRef(index uint) *Object {
	return lv[index].Ref
}
