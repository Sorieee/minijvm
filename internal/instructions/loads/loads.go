// 加载指令：局部变量表 → 操作数栈（M05，opcode 0x15–0x2d）。
//
// 每种类型一个通用格式（1 字节索引）+ _0.._3 短格式（无操作数，
// 索引编码进 opcode）。加载指令只搬运、不解释位模式。
package loads

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// ---- int（0x15 + 0x1a–0x1d）----

// ILOAD 加载 int（0x15）。
type ILOAD struct{ base.Index8Instruction }

func (instr *ILOAD) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(frame.LocalVars.GetInt(instr.Index))
}

// ILOAD_0 加载局部变量 0 的 int（0x1a）。
type ILOAD_0 struct{ base.NoOperandsInstruction }

func (instr *ILOAD_0) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(frame.LocalVars.GetInt(0))
}

// ILOAD_1 加载局部变量 1 的 int（0x1b）。
type ILOAD_1 struct{ base.NoOperandsInstruction }

func (instr *ILOAD_1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(frame.LocalVars.GetInt(1))
}

// ILOAD_2 加载局部变量 2 的 int（0x1c）。
type ILOAD_2 struct{ base.NoOperandsInstruction }

func (instr *ILOAD_2) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(frame.LocalVars.GetInt(2))
}

// ILOAD_3 加载局部变量 3 的 int（0x1d）。
type ILOAD_3 struct{ base.NoOperandsInstruction }

func (instr *ILOAD_3) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushInt(frame.LocalVars.GetInt(3))
}

// ---- long（0x16 + 0x1e–0x21；long 占两槽，取槽 idx）----

// LLOAD 加载 long（0x16）。
type LLOAD struct{ base.Index8Instruction }

func (instr *LLOAD) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushLong(frame.LocalVars.GetLong(instr.Index))
}

// LLOAD_0 加载局部变量 0 的 long（0x1e）。
type LLOAD_0 struct{ base.NoOperandsInstruction }

func (instr *LLOAD_0) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushLong(frame.LocalVars.GetLong(0))
}

// LLOAD_1 加载局部变量 1 的 long（0x1f）。
type LLOAD_1 struct{ base.NoOperandsInstruction }

func (instr *LLOAD_1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushLong(frame.LocalVars.GetLong(1))
}

// LLOAD_2 加载局部变量 2 的 long（0x20）。
type LLOAD_2 struct{ base.NoOperandsInstruction }

func (instr *LLOAD_2) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushLong(frame.LocalVars.GetLong(2))
}

// LLOAD_3 加载局部变量 3 的 long（0x21）。
type LLOAD_3 struct{ base.NoOperandsInstruction }

func (instr *LLOAD_3) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushLong(frame.LocalVars.GetLong(3))
}

// ---- float（0x17 + 0x22–0x25）----

// FLOAD 加载 float（0x17）。
type FLOAD struct{ base.Index8Instruction }

func (instr *FLOAD) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushFloat(frame.LocalVars.GetFloat(instr.Index))
}

// FLOAD_0 加载局部变量 0 的 float（0x22）。
type FLOAD_0 struct{ base.NoOperandsInstruction }

func (instr *FLOAD_0) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushFloat(frame.LocalVars.GetFloat(0))
}

// FLOAD_1 加载局部变量 1 的 float（0x23）。
type FLOAD_1 struct{ base.NoOperandsInstruction }

func (instr *FLOAD_1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushFloat(frame.LocalVars.GetFloat(1))
}

// FLOAD_2 加载局部变量 2 的 float（0x24）。
type FLOAD_2 struct{ base.NoOperandsInstruction }

func (instr *FLOAD_2) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushFloat(frame.LocalVars.GetFloat(2))
}

// FLOAD_3 加载局部变量 3 的 float（0x25）。
type FLOAD_3 struct{ base.NoOperandsInstruction }

func (instr *FLOAD_3) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushFloat(frame.LocalVars.GetFloat(3))
}

// ---- double（0x18 + 0x26–0x29）----

// DLOAD 加载 double（0x18）。
type DLOAD struct{ base.Index8Instruction }

func (instr *DLOAD) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushDouble(frame.LocalVars.GetDouble(instr.Index))
}

// DLOAD_0 加载局部变量 0 的 double（0x26）。
type DLOAD_0 struct{ base.NoOperandsInstruction }

func (instr *DLOAD_0) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushDouble(frame.LocalVars.GetDouble(0))
}

// DLOAD_1 加载局部变量 1 的 double（0x27）。
type DLOAD_1 struct{ base.NoOperandsInstruction }

func (instr *DLOAD_1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushDouble(frame.LocalVars.GetDouble(1))
}

// DLOAD_2 加载局部变量 2 的 double（0x28）。
type DLOAD_2 struct{ base.NoOperandsInstruction }

func (instr *DLOAD_2) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushDouble(frame.LocalVars.GetDouble(2))
}

// DLOAD_3 加载局部变量 3 的 double（0x29）。
type DLOAD_3 struct{ base.NoOperandsInstruction }

func (instr *DLOAD_3) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushDouble(frame.LocalVars.GetDouble(3))
}

// ---- 引用（0x19 + 0x2a–0x2d）----

// ALOAD 加载引用（0x19）。
type ALOAD struct{ base.Index8Instruction }

func (instr *ALOAD) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushRef(frame.LocalVars.GetRef(instr.Index))
}

// ALOAD_0 加载局部变量 0 的引用（0x2a；实例方法里是 this，M06 可见）。
type ALOAD_0 struct{ base.NoOperandsInstruction }

func (instr *ALOAD_0) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushRef(frame.LocalVars.GetRef(0))
}

// ALOAD_1 加载局部变量 1 的引用（0x2b）。
type ALOAD_1 struct{ base.NoOperandsInstruction }

func (instr *ALOAD_1) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushRef(frame.LocalVars.GetRef(1))
}

// ALOAD_2 加载局部变量 2 的引用（0x2c）。
type ALOAD_2 struct{ base.NoOperandsInstruction }

func (instr *ALOAD_2) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushRef(frame.LocalVars.GetRef(2))
}

// ALOAD_3 加载局部变量 3 的引用（0x2d）。
type ALOAD_3 struct{ base.NoOperandsInstruction }

func (instr *ALOAD_3) Execute(frame *rtda.Frame) {
	frame.OperandStack.PushRef(frame.LocalVars.GetRef(3))
}

// ---- 0x2e–0x35：xaload 数组加载系列（M13 数组里程碑实现，此处跳过） ----
