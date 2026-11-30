// Instruction 接口与操作数结构（M05 任务 1，对应书 5.3 节）。
//
// 设计核心：FetchOperands 与 Execute 分离。解释器先统一取操作数并把
// NextPC 推进到下一指令，再执行——顺序指令零成本，分支指令只需在
// Execute 里覆盖 NextPC。
//
// 大多数指令没有操作数，通过嵌入下面四个结构之一复用 FetchOperands
// 的默认实现（Go 的嵌入=方法提升，书里的做法）。
package base

import "minijvm/internal/rtda"

// Instruction 是全部字节码指令的统一接口。
type Instruction interface {
	// FetchOperands 从字节码里读本指令的操作数（无操作数指令为空实现）。
	// 调用时 reader 已定位在操作数区起点（opcode 之后）。
	FetchOperands(reader *BytecodeReader)
	// Execute 在当前栈帧上执行。分支指令在此时覆盖 frame.NextPC；
	// 基准地址用 frame.Thread.PC()（本轮指令地址），不是 NextPC。
	Execute(frame *rtda.Frame)
}

// ---- 四个可嵌入的操作数结构 ----

// NoOperandsInstruction：无操作数指令（约 2/3 的指令都是）。
type NoOperandsInstruction struct{}

// FetchOperands 无操作数，空实现。
func (instr *NoOperandsInstruction) FetchOperands(reader *BytecodeReader) {}

// Index8Instruction：1 字节无符号索引（局部变量表索引，iload/istore 等）。
type Index8Instruction struct {
	Index uint
}

// FetchOperands 读 1 字节索引。
func (instr *Index8Instruction) FetchOperands(reader *BytecodeReader) {
	instr.Index = uint(reader.ReadUint8())
}

// Index16Instruction：2 字节无符号索引（ldc_w / ldc2_w / wide 前缀，M06 用）。
type Index16Instruction struct {
	Index uint
}

// FetchOperands 读 2 字节索引。
func (instr *Index16Instruction) FetchOperands(reader *BytecodeReader) {
	instr.Index = uint(reader.ReadUint16())
}

// BranchInstruction：2 字节有符号分支偏移（goto / if 系列嵌入）。
type BranchInstruction struct {
	Offset int
}

// FetchOperands 读 2 字节有符号偏移。
func (instr *BranchInstruction) FetchOperands(reader *BytecodeReader) {
	instr.Offset = int(reader.ReadInt16())
}

// Branch 把 frame.NextPC 改为「当前指令地址 + offset」。
// 基准是 thread.PC()（解释器每轮已设为本轮指令地址，JVMS §6.5 goto），
// 不是 NextPC——这里必然覆盖顺序推进的值。
func (instr *BranchInstruction) Branch(frame *rtda.Frame) {
	frame.NextPC = frame.Thread.PC() + instr.Offset
}
