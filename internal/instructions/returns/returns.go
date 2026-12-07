// 返回指令（M05，opcode 0xac–0xb1）。
//
// 不在书 ch5 的指令表里，但验收用例 1（iconst_1 iconst_2 iadd ireturn）
// 需要 ireturn，故 M05 就位。
//
// M05 语义（单方法执行，没有 invoke）：Execute 只把当前帧弹出
// （thread.PopFrame()），返回值留在被弹帧的操作数栈顶——Loop 的退出
// 条件是 thread 栈空，结束后从 firstFrame 的操作数栈顶取返回值。
// 六条指令这一步完全相同，差别只在「值的类型」，而值本身不动。
//
// M06 引入 invoke 后演进：先从自己栈顶 PopXxx 取返回值，弹帧，再压到
// 调用者帧的操作数栈（栈空即解释器结束，与书 ch5 一致）。
//
// RETURN（0xb1）返回 void：只弹帧，不搬运值，Loop 侧以「栈空 → 0」区分。
package returns

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// IRETURN 返回 int（0xac）。
type IRETURN struct{ base.NoOperandsInstruction }

func (instr *IRETURN) Execute(frame *rtda.Frame) {
	frame.Thread.PopFrame()
}

// LRETURN 返回 long（0xad）。
type LRETURN struct{ base.NoOperandsInstruction }

func (instr *LRETURN) Execute(frame *rtda.Frame) {
	frame.Thread.PopFrame()
}

// FRETURN 返回 float（0xae）。
type FRETURN struct{ base.NoOperandsInstruction }

func (instr *FRETURN) Execute(frame *rtda.Frame) {
	frame.Thread.PopFrame()
}

// DRETURN 返回 double（0xaf）。
type DRETURN struct{ base.NoOperandsInstruction }

func (instr *DRETURN) Execute(frame *rtda.Frame) {
	frame.Thread.PopFrame()
}

// ARETURN 返回引用（0xb0）。
type ARETURN struct{ base.NoOperandsInstruction }

func (instr *ARETURN) Execute(frame *rtda.Frame) {
	frame.Thread.PopFrame()
}

// RETURN 返回 void（0xb1）。
type RETURN struct{ base.NoOperandsInstruction }

func (instr *RETURN) Execute(frame *rtda.Frame) {
	frame.Thread.PopFrame()
}
