// JvmStack / Frame 验收测试（docs/milestones/M04-rtda.md 用例 7 及帧链部分）。
package rtda

import "testing"

// 用例 7：超过 maxSize 再压帧 → panic，文案必须是 java.lang.StackOverflowError。
func TestJvmStackOverflowPanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("超限 PushFrame 应 panic")
		}
		if r != "java.lang.StackOverflowError" {
			t.Errorf("panic = %v, want java.lang.StackOverflowError", r)
		}
	}()
	s := NewJvmStack(2)
	th := NewThread(2)
	s.PushFrame(NewFrame(th, 0, 0))
	s.PushFrame(NewFrame(th, 0, 0))
	s.PushFrame(NewFrame(th, 0, 0)) // 第 3 帧，超限
}

// 帧链：push/pop 的 LIFO 与 lower 方向（用例 8 的栈部分）。
func TestJvmStackFrameChain(t *testing.T) {
	s := NewJvmStack(8)
	th := NewThread(8)
	if !s.IsEmpty() || s.Size() != 0 {
		t.Fatal("新栈应为空")
	}
	if f := s.PopFrame(); f != nil {
		t.Fatalf("空栈 PopFrame = %v, want nil（解释器以栈空为结束条件）", f)
	}

	f1 := NewFrame(th, 1, 1)
	f2 := NewFrame(th, 2, 2)
	f3 := NewFrame(th, 3, 3)
	s.PushFrame(f1)
	s.PushFrame(f2)
	s.PushFrame(f3)
	if s.Size() != 3 || s.Top() != f3 {
		t.Fatalf("size/top = %d/%v, want 3/f3", s.Size(), s.Top())
	}
	// lower 链方向：新帧指向压栈前的栈顶。
	if f3.Lower() != f2 || f2.Lower() != f1 || f1.Lower() != nil {
		t.Error("lower 链断裂：f3→f2→f1→nil")
	}
	// 弹出顺序 = 压入逆序；弹出的帧对象保持完整。
	if got := s.PopFrame(); got != f3 {
		t.Errorf("PopFrame = %v, want f3", got)
	}
	if got := s.PopFrame(); got != f2 {
		t.Errorf("PopFrame = %v, want f2", got)
	}
	if got := s.PopFrame(); got != f1 {
		t.Errorf("PopFrame = %v, want f1", got)
	}
	if !s.IsEmpty() {
		t.Error("弹空后栈应为空")
	}
	// maxSize == 0 的栈拒绝任何压入。
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("maxSize=0 的栈 PushFrame 应 panic")
			}
		}()
		NewJvmStack(0).PushFrame(NewFrame(th, 0, 0))
	}()
}
