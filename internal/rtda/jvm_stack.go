// JVM 栈（M04 任务 5，对应书 4.5 节）。
package rtda

// JvmStack 是线程私有的 JVM 栈，用单链表实现（top 为栈顶）。
//
// maxSize 来自 -Xss 折算值。M04 用「帧数」近似计量（书的做法）：
// 不做字节级核算，一个方法调用记一帧。超过上限时 PushFrame 必须
// panic("java.lang.StackOverflowError")——M09 起改为抛真正的异常对象。
//
// PopFrame 在空栈时返回 nil（不 panic）：M05 解释器以「栈空」作为
// 程序正常结束的判定条件，不能在这里断言。
type JvmStack struct {
	maxSize uint   // 帧数上限（-Xss 的近似折算）
	size    uint   // 当前帧数
	top     *Frame // 链表头 = 栈顶帧
}

// NewJvmStack 构造 JVM 栈。
func NewJvmStack(maxSize uint) *JvmStack {
	return &JvmStack{
		maxSize: maxSize,
		top:     nil,
		size:    0,
	}
}

// PushFrame 把 frame 压成新栈顶：frame.lower 指向原栈顶。
// 帧数达到 maxSize 后再压入 → panic("java.lang.StackOverflowError")。
func (s *JvmStack) PushFrame(frame *Frame) {
	if s.size >= s.maxSize {
		panic("java.lang.StackOverflowError")
	}
	s.size++
	frame.lower = s.top
	s.top = frame
}

// PopFrame 弹出栈顶帧并返回（frame 仍是完整对象，交还调用方处理）；
// 空栈返回 nil。
func (s *JvmStack) PopFrame() *Frame {
	if s.size == 0 {
		return nil
	}
	s.size--
	frame := s.top
	s.top = s.top.lower
	return frame
}

// Top 返回栈顶帧（只看不弹）；空栈返回 nil。
func (s *JvmStack) Top() *Frame {
	return s.top
}

// Size 返回当前帧数。
func (s *JvmStack) Size() uint {
	return s.size
}

// IsEmpty 报告栈是否为空。
func (s *JvmStack) IsEmpty() bool {
	return s.size == 0

}
