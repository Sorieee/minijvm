// Thread 验收测试（docs/milestones/M04-rtda.md 用例 8）。
package rtda

import "testing"

// 用例 8：Thread 帧链 push/pop/current，链序正确。
func TestThreadFrameChain(t *testing.T) {
	th := NewThread(16)

	th.SetPC(100)
	if th.PC() != 100 {
		t.Errorf("PC = %d, want 100", th.PC())
	}
	if !th.IsStackEmpty() {
		t.Fatal("新线程栈应为空")
	}
	if f := th.PopFrame(); f != nil {
		t.Fatalf("空栈 PopFrame = %v, want nil", f)
	}
	if f := th.CurrentFrame(); f != nil {
		t.Fatalf("空栈 CurrentFrame = %v, want nil", f)
	}

	f1 := NewFrame(th, 1, 1)
	f2 := NewFrame(th, 2, 2)
	f3 := NewFrame(th, 3, 3)
	th.PushFrame(f1)
	th.PushFrame(f2)
	th.PushFrame(f3)

	// CurrentFrame / TopFrame 都指向栈顶 f3（只看不弹）。
	if cur := th.CurrentFrame(); cur != f3 {
		t.Errorf("CurrentFrame = %v, want f3", cur)
	}
	if top := th.TopFrame(); top != f3 {
		t.Errorf("TopFrame = %v, want f3", top)
	}
	if th.IsStackEmpty() {
		t.Error("栈不应为空")
	}

	// 弹出顺序 = 调用逆序（f3 → f2 → f1），最后栈空。
	if got := th.PopFrame(); got != f3 {
		t.Errorf("PopFrame = %v, want f3", got)
	}
	if got := th.PopFrame(); got != f2 {
		t.Errorf("PopFrame = %v, want f2", got)
	}
	if got := th.PopFrame(); got != f1 {
		t.Errorf("PopFrame = %v, want f1", got)
	}
	if !th.IsStackEmpty() {
		t.Error("弹空后应 IsStackEmpty")
	}
}

// Thread 透传 JvmStack 的限深：-Xss 折算的帧数上限生效。
func TestThreadStackOverflow(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("超限 PushFrame 应 panic")
		}
		if r != "java.lang.StackOverflowError" {
			t.Errorf("panic = %v, want java.lang.StackOverflowError", r)
		}
	}()
	th := NewThread(2) // 帧数上限 2
	th.PushFrame(NewFrame(th, 0, 0))
	th.PushFrame(NewFrame(th, 0, 0))
	th.PushFrame(NewFrame(th, 0, 0)) // 第 3 帧
}
