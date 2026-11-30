// 线程（M04 任务 6，对应书 4.6 节）。
package rtda

// Thread 是一个线程私有的执行状态：程序计数器 + JVM 栈。
//
// pc 指向「正在执行」的指令地址；解释器（M05）每执行完一条指令，
// 按 frame.NextPC 或顺序推进来更新它。多线程在 M04 只是数据结构，
// 不涉及调度。
type Thread struct {
	pc    int
	stack *JvmStack
}

// NewThread 按 -Xss 折算值构造线程栈。
//
// 计量近似（书的做法）：xss 字节值直接当作帧数上限传给 JvmStack，
// 不做字节级核算——默认 512 KiB 意味着上限 524288 帧，实际不可能触顶，
// 只有显式传小值（如 -Xss8）时 StackOverflowError 才可观测。
func NewThread(xss int) *Thread {
	return &Thread{
		pc:    0,
		stack: NewJvmStack(uint(xss)),
	}
}

// PC 返回程序计数器。
func (t *Thread) PC() int {
	return t.pc
}

// SetPC 设置程序计数器。
func (t *Thread) SetPC(pc int) {
	t.pc = pc
}

// PushFrame 压入一帧（透传 JvmStack，含 StackOverflowError 判定）。
func (t *Thread) PushFrame(frame *Frame) {
	t.stack.PushFrame(frame)
}

// PopFrame 弹出栈顶帧；空栈返回 nil（解释器以此为结束条件）。
func (t *Thread) PopFrame() *Frame {
	return t.stack.PopFrame()
}

// CurrentFrame 返回当前正在执行的帧（= 栈顶帧）；空栈返回 nil。
//
// 与 TopFrame 语义相同，只是执行引擎视角的别名——M05 的指令实现
// 里统一用 CurrentFrame，读起来更贴近「当前方法上下文」。
func (t *Thread) CurrentFrame() *Frame {
	return t.stack.Top()
}

// TopFrame 返回栈顶帧（只看不弹）；空栈返回 nil。
func (t *Thread) TopFrame() *Frame {
	return t.stack.Top()
}

// IsStackEmpty 报告线程栈是否已空。
func (t *Thread) IsStackEmpty() bool {
	return t.stack.IsEmpty()
}
