// 常量加载指令（M05，JVMS §6.5，opcode 0x00–0x10）。
package constants

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// NOP 什么都不做（0x00）。
type NOP struct{ base.NoOperandsInstruction }

func (instr *NOP) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ACONST_NULL 把 null 引用压栈（0x01）。
type ACONST_NULL struct{ base.NoOperandsInstruction }

func (instr *ACONST_NULL) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ICONST_M1 把 int -1 压栈（0x02）。
type ICONST_M1 struct{ base.NoOperandsInstruction }

func (instr *ICONST_M1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ICONST_0 把 int 0 压栈（0x03）。
type ICONST_0 struct{ base.NoOperandsInstruction }

func (instr *ICONST_0) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ICONST_1 把 int 1 压栈（0x04）。
type ICONST_1 struct{ base.NoOperandsInstruction }

func (instr *ICONST_1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ICONST_2 把 int 2 压栈（0x05）。
type ICONST_2 struct{ base.NoOperandsInstruction }

func (instr *ICONST_2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ICONST_3 把 int 3 压栈（0x06）。
type ICONST_3 struct{ base.NoOperandsInstruction }

func (instr *ICONST_3) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ICONST_4 把 int 4 压栈（0x07）。
type ICONST_4 struct{ base.NoOperandsInstruction }

func (instr *ICONST_4) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ICONST_5 把 int 5 压栈（0x08）。
type ICONST_5 struct{ base.NoOperandsInstruction }

func (instr *ICONST_5) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// LCONST_0 把 long 0 压栈（0x09，占两槽）。
type LCONST_0 struct{ base.NoOperandsInstruction }

func (instr *LCONST_0) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// LCONST_1 把 long 1 压栈（0x0a）。
type LCONST_1 struct{ base.NoOperandsInstruction }

func (instr *LCONST_1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// FCONST_0 把 float 0 压栈（0x0b）。
type FCONST_0 struct{ base.NoOperandsInstruction }

func (instr *FCONST_0) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// FCONST_1 把 float 1 压栈（0x0c）。
type FCONST_1 struct{ base.NoOperandsInstruction }

func (instr *FCONST_1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// FCONST_2 把 float 2 压栈（0x0d）。
type FCONST_2 struct{ base.NoOperandsInstruction }

func (instr *FCONST_2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DCONST_0 把 double 0 压栈（0x0e，占两槽）。
type DCONST_0 struct{ base.NoOperandsInstruction }

func (instr *DCONST_0) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DCONST_1 把 double 1 压栈（0x0f）。
type DCONST_1 struct{ base.NoOperandsInstruction }

func (instr *DCONST_1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ---- 带操作数的常量 ----

// BIPUSH 把随后的 1 字节有符号数扩展成 int 压栈（0x10）。
type BIPUSH struct {
	Val int8
}

func (instr *BIPUSH) FetchOperands(reader *base.BytecodeReader) {
	panic("TODO(M05): not implemented")
}
func (instr *BIPUSH) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// SIPUSH 把随后的 2 字节有符号数扩展成 int 压栈（0x11）。
type SIPUSH struct {
	Val int16
}

func (instr *SIPUSH) FetchOperands(reader *base.BytecodeReader) {
	panic("TODO(M05): not implemented")
}
func (instr *SIPUSH) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }
