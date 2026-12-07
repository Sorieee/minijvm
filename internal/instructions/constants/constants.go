// 常量加载指令（M05，JVMS §6.5，opcode 0x00–0x10）。
package constants

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// NOP 什么都不做（0x00）。
type NOP struct{ base.NoOperandsInstruction }

func (instr *NOP) Execute(frame *rtda.Frame) {
	return
}

// ACONST_NULL 把 null 引用压栈（0x01）。
type ACONST_NULL struct{ base.NoOperandsInstruction }

func (instr *ACONST_NULL) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushRef(nil)
}

// ICONST_M1 把 int -1 压栈（0x02）。
type ICONST_M1 struct{ base.NoOperandsInstruction }

func (instr *ICONST_M1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(-1)
}

// ICONST_0 把 int 0 压栈（0x03）。
type ICONST_0 struct{ base.NoOperandsInstruction }

func (instr *ICONST_0) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(0)
}

// ICONST_1 把 int 1 压栈（0x04）。
type ICONST_1 struct{ base.NoOperandsInstruction }

func (instr *ICONST_1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(1)
}

// ICONST_2 把 int 2 压栈（0x05）。
type ICONST_2 struct{ base.NoOperandsInstruction }

func (instr *ICONST_2) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(2)
}

// ICONST_3 把 int 3 压栈（0x06）。
type ICONST_3 struct{ base.NoOperandsInstruction }

func (instr *ICONST_3) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(3)
}

// ICONST_4 把 int 4 压栈（0x07）。
type ICONST_4 struct{ base.NoOperandsInstruction }

func (instr *ICONST_4) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(4)
}

// ICONST_5 把 int 5 压栈（0x08）。
type ICONST_5 struct{ base.NoOperandsInstruction }

func (instr *ICONST_5) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(5)
}

// ---- lconst / fconst / dconst：long 压两槽；float/double 由 PushXxx 存位模式----

// LCONST_0 把 long 0 压栈（0x09，占两槽）。
type LCONST_0 struct{ base.NoOperandsInstruction }

func (instr *LCONST_0) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushLong(0)
}

// LCONST_1 把 long 1 压栈（0x0a）。
type LCONST_1 struct{ base.NoOperandsInstruction }

func (instr *LCONST_1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushLong(1)
}

// FCONST_0 把 float 0 压栈（0x0b）。
type FCONST_0 struct{ base.NoOperandsInstruction }

func (instr *FCONST_0) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushFloat(0)
}

// FCONST_1 把 float 1 压栈（0x0c）。
type FCONST_1 struct{ base.NoOperandsInstruction }

func (instr *FCONST_1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushFloat(1)
}

// FCONST_2 把 float 2 压栈（0x0d）。
type FCONST_2 struct{ base.NoOperandsInstruction }

func (instr *FCONST_2) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushFloat(2)
}

// DCONST_0 把 double 0 压栈（0x0e，占两槽）。
type DCONST_0 struct{ base.NoOperandsInstruction }

func (instr *DCONST_0) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushDouble(0)
}

// DCONST_1 把 double 1 压栈（0x0f）。
type DCONST_1 struct{ base.NoOperandsInstruction }

func (instr *DCONST_1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushDouble(1)
}

// ---- 带操作数的常量 ----

// BIPUSH 把随后的 1 字节有符号数扩展成 int 压栈（0x10）。
//
// 符号扩展分两处、各管一段：FetchOperands 时 reader.ReadInt8() 得到
// int8；Execute 时 int8→int32 窄转宽天然带符号（如字节 0x80 → -128）。
type BIPUSH struct {
	Val int8
}

func (instr *BIPUSH) FetchOperands(reader *base.BytecodeReader) {
	instr.Val = reader.ReadInt8()
}

func (instr *BIPUSH) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(int32(instr.Val))
}

// SIPUSH 把随后的 2 字节有符号数扩展成 int 压栈（0x11）。
// 同 BIPUSH，操作数是 int16。
type SIPUSH struct {
	Val int16
}

func (instr *SIPUSH) FetchOperands(reader *base.BytecodeReader) {
	instr.Val = reader.ReadInt16()
}

func (instr *SIPUSH) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(int32(instr.Val))
}
