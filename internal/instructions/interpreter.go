// 解释器循环（M05 任务 4，对应书 5.5 节）。
package instructions

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// Loop 解释执行 thread 上的帧栈（fetch-decode-execute，见里程碑文档图）。
//
// M05 阶段只执行**单个方法**：firstFrame 由调用方（-Xtest）按 test()
// 的 maxLocals/maxStack 构造，code 是该方法的字节码。M06 引入
// heap.Method 后 frame 自持方法信息，签名演进为 Loop(thread)。
//
// 每轮：
//  1. frame = thread.CurrentFrame()（M05 恒为 firstFrame）
//  2. pc = frame.NextPC；thread.SetPC(pc)   ← 本轮指令地址（分支基准）
//  3. inst = NewInstruction(code[pc])       ← decode，未实现 → 中断报助记符
//  4. reader.Reset(code, pc+1)；inst.FetchOperands(reader)
//  5. frame.NextPC = reader.PC              ← 顺序推进（先写）
//  6. inst.Execute(frame)                   ← 分支覆盖 NextPC（后写）；ireturn 弹帧
//
// 退出：thread 栈空（M05 由 ireturn 弹帧触发）。返回值 = 弹出的
// firstFrame 操作数栈顶 int（-Xtest 打印它；void 方法约定返回 0）。
//
// 错误约定（panic 风格，与 rtda 一致）：
//   - 未实现 opcode："opcode 0x?? (mnemonic) not implemented"
//   - 整数除零："java.lang.ArithmeticException: / by zero"（math 包检查，
//     M09 换真异常对象）
//     cmd 层（-Xtest）负责 recover 并转成用户可读输出。
func Loop(thread *rtda.Thread, firstFrame *rtda.Frame, code []byte) int {
	thread.PushFrame(firstFrame)

	reader := &base.BytecodeReader{} // 循环外建，每轮 Reset 复用（免重复分配）
	for !thread.IsStackEmpty() {
		frame := thread.CurrentFrame()
		pc := frame.NextPC
		thread.SetPC(pc) // 本轮指令地址：分支指令的偏移基准（JVMS §6.5）

		inst := NewInstruction(code[pc]) // decode：未实现 → UnimplementedInstruction
		reader.Reset(code, pc+1)         // reader 定位到操作数区起点
		inst.FetchOperands(reader)
		frame.NextPC = reader.PC // 顺序推进（先写）

		inst.Execute(frame) // 分支指令覆盖 NextPC（后写）；ireturn 弹帧
	}

	// 退出：返回指令把 firstFrame 弹出，thread 栈空。返回值在被弹帧的
	// 操作数栈顶（ireturn 留值不取）；void return 只弹帧不搬值，栈是
	// 空的——约定返回 0，与 -Xtest 的「打印 int」出口对齐。
	if firstFrame.OperandStack.Size() == 0 {
		return 0
	}
	return int(firstFrame.OperandStack.PopInt())
}
