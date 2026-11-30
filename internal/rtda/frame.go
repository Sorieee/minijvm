// 栈帧（M04 任务 4，对应书 4.4 节）。
package rtda

// Frame 是栈帧：一次方法调用的私有数据区，同时是 JvmStack 链表的节点。
//
// lower 指向下层（更早调用的）帧——链表方向与调用栈一致，栈顶是
// JvmStack.top；pop 即把 top 换成 lower。
//
// LocalVars / OperandStack 的容量来自方法的 Code 属性
// （maxLocals / maxStack，M03 已解析）；M04 阶段由构造参数传入，
// M06 引入 heap.Method 后改从 Method 里取（Frame 增加 Method 字段）。
//
// NextPC 由跳转指令改写（M05 的 goto/if 系列）：解释器每执行完一条
// 指令，把 Thread.pc 设为 frame.NextPC 再取下一条。
type Frame struct {
	lower *Frame
	// LocalVars 是切片别名，按值持有即可——拷贝的只是切片头，
	// 底层数组共享（书里同样是值字段）；OperandStack 含 size 游标，
	// 必须指针。
	LocalVars    LocalVars
	OperandStack *OperandStack
	Thread       *Thread
	NextPC       int
}

// NewFrame 构造栈帧并按容量分配局部变量表与操作数栈。
func NewFrame(thread *Thread, maxLocals, maxStack uint16) *Frame {
	return &Frame{
		Thread:       thread,
		LocalVars:    NewLocalVars(maxLocals),
		OperandStack: NewOperandStack(maxStack),
	}
}

// Lower 返回下层帧；本帧是栈底时返回 nil。
func (f *Frame) Lower() *Frame {
	return f.lower
}
