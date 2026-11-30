// 比较与条件分支指令（M05，opcode 0x94–0xa4）。
//
// 两族：
//   - 数值比较产生 int 压栈（lcmp / fcmpl / fcmpg / dcmpl / dcmpg），
//     供后续 ifeq 系列消费；浮点 NaN 语义必须在 fcmpl/fcmpg 区分：
//     NaN 时 fcmpl 压 -1、fcmpg 压 +1（l/d 同理），Java 编译器据此
//     生成「尽量往一个方向分支」的代码
//   - 条件分支直接弹栈比较：满足 → Branch（覆盖 NextPC），不满足 → 什么都不做
//
// 全部为 BranchInstruction 嵌入（FetchOperands 复用）。
package comparisons

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// ---- 数值比较（0x94–0x98，产生 int 压栈）----

// LCMP long 比较（0x94）：val1>val2→+1、=→0、<→-1。
type LCMP struct{ base.NoOperandsInstruction }

func (instr *LCMP) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// FCMPL float 比较，NaN 视为「小于」（0x95：NaN → -1）。
type FCMPL struct{ base.NoOperandsInstruction }

func (instr *FCMPL) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// FCMPG float 比较，NaN 视为「大于」（0x96：NaN → +1）。
type FCMPG struct{ base.NoOperandsInstruction }

func (instr *FCMPG) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DCMPL double 比较，NaN 视为「小于」（0x97）。
type DCMPL struct{ base.NoOperandsInstruction }

func (instr *DCMPL) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// DCMPG double 比较，NaN 视为「大于」（0x98）。
type DCMPG struct{ base.NoOperandsInstruction }

func (instr *DCMPG) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ---- if_icmp 系列（0x9f–0xa4，弹两个 int 比较）----

// IF_ICMP_EQ val1 == val2 则跳转（0x9f）。
type IF_ICMP_EQ struct{ base.BranchInstruction }

func (instr *IF_ICMP_EQ) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IF_ICMP_NE val1 != val2 则跳转（0xa0）。
type IF_ICMP_NE struct{ base.BranchInstruction }

func (instr *IF_ICMP_NE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IF_ICMP_LT val1 < val2 则跳转（0xa1）。
type IF_ICMP_LT struct{ base.BranchInstruction }

func (instr *IF_ICMP_LT) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IF_ICMP_GE val1 >= val2 则跳转（0xa2）。
type IF_ICMP_GE struct{ base.BranchInstruction }

func (instr *IF_ICMP_GE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IF_ICMP_GT val1 > val2 则跳转（0xa3）。
type IF_ICMP_GT struct{ base.BranchInstruction }

func (instr *IF_ICMP_GT) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IF_ICMP_LE val1 <= val2 则跳转（0xa4）。
type IF_ICMP_LE struct{ base.BranchInstruction }

func (instr *IF_ICMP_LE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// ---- if 系列（0x99–0x9e，弹一个 int 与 0 比较）----

// IFEQ val == 0 则跳转（0x99）。
type IFEQ struct{ base.BranchInstruction }

func (instr *IFEQ) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IFNE val != 0 则跳转（0x9a）。
type IFNE struct{ base.BranchInstruction }

func (instr *IFNE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IFLT val < 0 则跳转（0x9b）。
type IFLT struct{ base.BranchInstruction }

func (instr *IFLT) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IFGE val >= 0 则跳转（0x9c）。
type IFGE struct{ base.BranchInstruction }

func (instr *IFGE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IFGT val > 0 则跳转（0x9d）。
type IFGT struct{ base.BranchInstruction }

func (instr *IFGT) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// IFLE val <= 0 则跳转（0x9e）。
type IFLE struct{ base.BranchInstruction }

func (instr *IFLE) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// if_acmpeq / if_acmpne（0xa5/0xa6，引用判等）在 M06 references 包补——
// M05 阶段还没有可操作的引用对象。
