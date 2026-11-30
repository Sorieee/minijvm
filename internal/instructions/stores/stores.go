// 存储指令：操作数栈 → 局部变量表（M05，opcode 0x36–0x4e）。
//
// 与 loads 完全镜像：通用格式（1 字节索引）+ _0.._3 短格式。
// long/double 存储占 idx、idx+1 两槽（先弹再存：PopLong 后 SetLong）。
package stores

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// ---- int（0x36 + 0x3b–0x3e）----

// ISTORE 存储 int（0x36）。
type ISTORE struct{ base.Index8Instruction }

func (instr *ISTORE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ISTORE_0 存储 int 到局部变量 0（0x3b）。
type ISTORE_0 struct{ base.NoOperandsInstruction }

func (instr *ISTORE_0) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ISTORE_1 存储 int 到局部变量 1（0x3c）。
type ISTORE_1 struct{ base.NoOperandsInstruction }

func (instr *ISTORE_1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ISTORE_2 存储 int 到局部变量 2（0x3d）。
type ISTORE_2 struct{ base.NoOperandsInstruction }

func (instr *ISTORE_2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ISTORE_3 存储 int 到局部变量 3（0x3e）。
type ISTORE_3 struct{ base.NoOperandsInstruction }

func (instr *ISTORE_3) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ---- long（0x37 + 0x3f–0x42）----

// LSTORE 存储 long（0x37，占两槽）。
type LSTORE struct{ base.Index8Instruction }

func (instr *LSTORE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// LSTORE_0 存储 long 到局部变量 0（0x3f）。
type LSTORE_0 struct{ base.NoOperandsInstruction }

func (instr *LSTORE_0) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// LSTORE_1 存储 long 到局部变量 1（0x40）。
type LSTORE_1 struct{ base.NoOperandsInstruction }

func (instr *LSTORE_1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// LSTORE_2 存储 long 到局部变量 2（0x41）。
type LSTORE_2 struct{ base.NoOperandsInstruction }

func (instr *LSTORE_2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// LSTORE_3 存储 long 到局部变量 3（0x42）。
type LSTORE_3 struct{ base.NoOperandsInstruction }

func (instr *LSTORE_3) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ---- float（0x38 + 0x43–0x46）----

// FSTORE 存储 float（0x38）。
type FSTORE struct{ base.Index8Instruction }

func (instr *FSTORE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// FSTORE_0 存储 float 到局部变量 0（0x43）。
type FSTORE_0 struct{ base.NoOperandsInstruction }

func (instr *FSTORE_0) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// FSTORE_1 存储 float 到局部变量 1（0x44）。
type FSTORE_1 struct{ base.NoOperandsInstruction }

func (instr *FSTORE_1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// FSTORE_2 存储 float 到局部变量 2（0x45）。
type FSTORE_2 struct{ base.NoOperandsInstruction }

func (instr *FSTORE_2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// FSTORE_3 存储 float 到局部变量 3（0x46）。
type FSTORE_3 struct{ base.NoOperandsInstruction }

func (instr *FSTORE_3) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ---- double（0x39 + 0x47–0x4a）----

// DSTORE 存储 double（0x39，占两槽）。
type DSTORE struct{ base.Index8Instruction }

func (instr *DSTORE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DSTORE_0 存储 double 到局部变量 0（0x47）。
type DSTORE_0 struct{ base.NoOperandsInstruction }

func (instr *DSTORE_0) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DSTORE_1 存储 double 到局部变量 1（0x48）。
type DSTORE_1 struct{ base.NoOperandsInstruction }

func (instr *DSTORE_1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DSTORE_2 存储 double 到局部变量 2（0x49）。
type DSTORE_2 struct{ base.NoOperandsInstruction }

func (instr *DSTORE_2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DSTORE_3 存储 double 到局部变量 3（0x4a）。
type DSTORE_3 struct{ base.NoOperandsInstruction }

func (instr *DSTORE_3) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ---- 引用（0x3a + 0x4b–0x4e）----

// ASTORE 存储引用（0x3a）。
type ASTORE struct{ base.Index8Instruction }

func (instr *ASTORE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ASTORE_0 存储引用到局部变量 0（0x4b）。
type ASTORE_0 struct{ base.NoOperandsInstruction }

func (instr *ASTORE_0) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ASTORE_1 存储引用到局部变量 1（0x4c）。
type ASTORE_1 struct{ base.NoOperandsInstruction }

func (instr *ASTORE_1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ASTORE_2 存储引用到局部变量 2（0x4d）。
type ASTORE_2 struct{ base.NoOperandsInstruction }

func (instr *ASTORE_2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ASTORE_3 存储引用到局部变量 3（0x4e）。
type ASTORE_3 struct{ base.NoOperandsInstruction }

func (instr *ASTORE_3) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ---- 0x4f–0x56：xastore 数组存储系列（M13 数组里程碑实现，此处跳过） ----
