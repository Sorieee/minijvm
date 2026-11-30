// 操作数栈（M04 任务 3，对应书 4.3 节）。
package rtda

import "math"

// OperandStack 是栈帧的操作数栈，按 maxStack（classfile.CodeAttribute）
// 预分配槽数组，size 指向下一个空闲槽（= 已用槽数）。
//
// 与 LocalVars 同一套槽语义：long/double 占两槽（Push 后 size += 2，
// 第二槽只占位）；越界（下溢/溢出）依赖切片与 size 检查 panic，约定见
// 包 doc。指令集（M05）是它的唯一生产者/消费者。
type OperandStack struct {
	slots []Slot
	size  uint
}

// NewOperandStack 按 maxStack 分配操作数栈。
func NewOperandStack(maxStack uint16) *OperandStack {
	return &OperandStack{slots: make([]Slot, maxStack)}
}

// Size 返回当前已用槽数（long/double 计 2），测试与传参复制用。
func (s *OperandStack) Size() uint {
	return s.size
}

// ---- int / float：单槽 ----

// PushInt 压入一个 int（单槽）。
func (s *OperandStack) PushInt(val int32) {
	s.slots[s.size] = Slot{Num: val}
	s.size++
}

// PopInt 弹出一个 int（单槽，LIFO）。栈空时下溢 panic。
//
// 文案注意：不要用 "java.lang.StackOverflowError"——那是 JVM 栈帧溢出
// （JvmStack）的异常，M04 用例 7 专属检测它；操作数栈下溢是另一类错误
// （字节码校验保证不会发生），混用会让 M05 调试时分不清错在哪层。
func (s *OperandStack) PopInt() int32 {
	if s.size == 0 {
		panic("operand stack is empty!")
	}
	s.size--
	return s.slots[s.size].Num
}

// PushFloat 压入一个 float（位模式存入）。
func (s *OperandStack) PushFloat(val float32) {
	s.slots[s.size] = Slot{Num: int32(math.Float32bits(val))}
	s.size++
}

// PopFloat 弹出一个 float（位模式还原）。
func (s *OperandStack) PopFloat() float32 {
	if s.size == 0 {
		panic("operand stack is empty!")
	}
	s.size--
	return math.Float32frombits(uint32(s.slots[s.size].Num))
}

// ---- long / double：占两槽 ----

// PushLong 压入一个 long：低 32 位进槽 size，高 32 位进槽 size+1，
// 两个槽都写完后 size += 2（缺第二次自增会让后续 PopLong 假下溢、
// 或让紧随的 PushInt 覆盖高槽）。
func (s *OperandStack) PushLong(val int64) {
	s.slots[s.size] = Slot{Num: int32(val)}
	s.slots[s.size+1] = Slot{Num: int32(val >> 32)}
	s.size += 2
}

// PopLong 弹出一个 long：低 32 位在 slots[size]、高 32 位在 slots[size+1]，
// 先减 size 再读。拼回前先转 uint32 断掉符号扩展（int32 直接转 int64
// 会把负数高位污染成全 1，同 LocalVars.GetLong 的坑）。
func (s *OperandStack) PopLong() int64 {
	if s.size < 2 {
		panic("operand stack is empty!")
	}
	s.size -= 2
	low := int64(uint32(s.slots[s.size].Num))
	high := int64(uint32(s.slots[s.size+1].Num))
	return low | high<<32
}

// PushDouble 压入一个 double（math.Float64bits 拆两槽；float64 直接
// 转 int 是数值截断，不是取位模式）。
func (s *OperandStack) PushDouble(val float64) {
	bits := math.Float64bits(val)
	s.slots[s.size] = Slot{Num: int32(bits)}
	s.slots[s.size+1] = Slot{Num: int32(bits >> 32)}
	s.size += 2
}

// PopDouble 弹出一个 double（两槽位模式拼回，先转 uint32 断符号扩展）。
func (s *OperandStack) PopDouble() float64 {
	if s.size < 2 {
		panic("operand stack is empty!")
	}
	s.size -= 2
	low := uint64(uint32(s.slots[s.size].Num))
	high := uint64(uint32(s.slots[s.size+1].Num))
	return math.Float64frombits(low | high<<32)
}

// ---- ref / 原始槽 ----

// PushRef 压入一个引用（可为 nil，对应 aconst_null）。
func (s *OperandStack) PushRef(ref *Object) {
	s.slots[s.size] = Slot{Ref: ref}
	s.size++
}

// PopRef 弹出一个引用（可能为 nil）。
//
// 注意 M09/M12 的语义：返回前是否清空槽位影响 GC 可达性，M04 阶段
// 不清（书也不清），留 TODO 到 M15 GC 再议。
func (s *OperandStack) PopRef() *Object {
	if s.size == 0 {
		panic("operand stack is empty!")
	}
	s.size--
	return s.slots[s.size].Ref
}

// PushSlot / PopSlot 成对搬运整个槽（M06 invoke 传参复制用：
// 从调用者栈顶按参数槽数依次 PopSlot，填进新帧的局部变量表）。
func (s *OperandStack) PushSlot(slot Slot) {
	s.slots[s.size] = slot
	s.size++
}

// PopSlot 弹出一个原始槽（单槽，不做类型解释）。
func (s *OperandStack) PopSlot() Slot {
	if s.size == 0 {
		panic("operand stack is empty!")
	}
	s.size--
	return s.slots[s.size]
}

// Clear 把 size 归零。方法返回后帧会被复用（M05 调用返回路径），
// 槽内残留值不必逐个清空——后续 push 会覆盖；引用可达性留 M15 GC 再议。
func (s *OperandStack) Clear() {
	s.size = 0
}
