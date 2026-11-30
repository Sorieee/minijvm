// 栈操作指令：不经过局部变量表，直接操纵操作数栈顶（M05，opcode 0x57–0x5f）。
//
// 语义按「槽」定义（JVMS §6.5）：pop/dup 操作 1 个槽，pop2/dup2 操作
// 2 个槽——long/double 只是一个值占两槽，dup2 复制两槽等价复制一个
// long/double；但对 cat2 的两个 cat1 值（两个 int）同样成立，所以实现
// 必须按槽搬运（PushSlot/PopSlot），不能按数值类型想当然。
// dup_x1 / dup_x2 / dup2_x1 / dup2_x2 是「插入式」复制，最容易写反，
// 每条都要有单测（见里程碑关键难点）。
package stack

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// POP 弹出栈顶 1 个槽（0x57，弹掉的值丢弃）。
type POP struct{ base.NoOperandsInstruction }

func (instr *POP) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// POP2 弹出栈顶 2 个槽（0x58）。
type POP2 struct{ base.NoOperandsInstruction }

func (instr *POP2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DUP 复制栈顶 1 个槽并压回（0x59）：… v → … v v。
type DUP struct{ base.NoOperandsInstruction }

func (instr *DUP) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DUP_X1 复制栈顶 1 槽，插到 2 槽之下（0x5a）：… v2 v1 → … v1 v2 v1。
type DUP_X1 struct{ base.NoOperandsInstruction }

func (instr *DUP_X1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DUP_X2 复制栈顶 1 槽，插到 3 槽之下（0x5b）：… v3 v2 v1 → … v1 v3 v2 v1。
type DUP_X2 struct{ base.NoOperandsInstruction }

func (instr *DUP_X2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DUP2 复制栈顶 2 个槽（0x5c）：… v2 v1 → … v2 v1 v2 v1。
type DUP2 struct{ base.NoOperandsInstruction }

func (instr *DUP2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DUP2_X1 复制栈顶 2 槽，插到 1 槽之下（0x5d）：… v3 v2 v1 → … v2 v1 v3 v2 v1。
type DUP2_X1 struct{ base.NoOperandsInstruction }

func (instr *DUP2_X1) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DUP2_X2 复制栈顶 2 槽，插到 2 槽之下（0x5e）：… v4 v3 v2 v1 → … v2 v1 v4 v3 v2 v1。
type DUP2_X2 struct{ base.NoOperandsInstruction }

func (instr *DUP2_X2) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// SWAP 交换栈顶 2 个槽（0x5f，只能用于 cat1：int/float/ref）。
type SWAP struct{ base.NoOperandsInstruction }

func (instr *SWAP) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }
