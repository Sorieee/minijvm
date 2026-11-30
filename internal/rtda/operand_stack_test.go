// OperandStack 验收测试（docs/milestones/M04-rtda.md 用例 5、6）。
package rtda

import (
	"math"
	"testing"
)

// 用例 5：100 个 int 进出，LIFO 顺序正确。
func TestOperandStackIntLIFO(t *testing.T) {
	s := NewOperandStack(128)
	for i := 0; i < 100; i++ {
		s.PushInt(int32(i))
	}
	if s.Size() != 100 {
		t.Fatalf("size = %d, want 100", s.Size())
	}
	for i := 99; i >= 0; i-- {
		if got := s.PopInt(); got != int32(i) {
			t.Fatalf("LIFO 顺序错：第 %d 个弹出 %d, want %d", 99-i, got, i)
		}
	}
	if !func() bool { s.PushInt(1); defer s.Clear(); return s.Size() == 1 }() {
		t.Error("Clear 后 size 应为 0")
	}
}

// 用例 6：PushLong 后 PushInt → PopInt 先出、PopLong 后出且值正确。
// 这是双槽语义与 LIFO 交互的关键用例。
func TestOperandStackLongThenInt(t *testing.T) {
	s := NewOperandStack(16)
	s.PushLong(-1)
	if s.Size() != 2 { // long 占两槽
		t.Errorf("PushLong 后 size = %d, want 2", s.Size())
	}
	s.PushInt(42)
	if got := s.PopInt(); got != 42 {
		t.Errorf("PopInt = %d, want 42（单槽先出）", got)
	}
	if got := s.PopLong(); got != -1 {
		t.Errorf("PopLong = %d, want -1", got)
	}
}

// long / double 边界值往返（符号扩展坑的回归防线）。
func TestOperandStackLongDoubleRoundTrip(t *testing.T) {
	s := NewOperandStack(16)
	for _, v := range []int64{-1, math.MinInt64, math.MaxInt64, 0x1_80000000, 1 << 40, 1234567890123} {
		s.PushLong(v)
		if s.Size() != 2 {
			t.Fatalf("PushLong(%#x) 后 size = %d, want 2", v, s.Size())
		}
		if got := s.PopLong(); got != v {
			t.Errorf("PushLong/PopLong(%#x) = %#x", v, got)
		}
	}
	for _, v := range []float64{-3.14159, math.MaxFloat64, math.SmallestNonzeroFloat64, -0.0, 0} {
		s.PushDouble(v)
		if got := s.PopDouble(); got != v {
			t.Errorf("PushDouble/PopDouble(%v) = %v", v, got)
		}
	}
}

// float / ref（含 aconst_null）/ PushSlot-PopSlot 裸搬运。
func TestOperandStackFloatRefSlot(t *testing.T) {
	s := NewOperandStack(16)
	for _, v := range []float32{-3.14, math.MaxFloat32} {
		s.PushFloat(v)
		if got := s.PopFloat(); got != v {
			t.Errorf("PushFloat/PopFloat(%v) = %v", v, got)
		}
	}
	obj := &Object{}
	s.PushRef(obj)
	if got := s.PopRef(); got != obj {
		t.Error("PushRef/PopRef 引用不一致")
	}
	s.PushRef(nil)
	if got := s.PopRef(); got != nil {
		t.Error("PushRef(nil) 应弹出 nil")
	}
	s.PushSlot(Slot{Num: 1})
	s.PushSlot(Slot{Num: 2})
	if got := s.PopSlot(); got.Num != 2 {
		t.Errorf("PopSlot.Num = %d, want 2（LIFO）", got.Num)
	}
	if got := s.PopSlot(); got.Num != 1 {
		t.Errorf("PopSlot.Num = %d, want 1", got.Num)
	}
}

// 下溢 panic 文案（区别于 JvmStack 的 StackOverflowError）。
func TestOperandStackUnderflowPanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("空栈 PopInt 应 panic")
		}
		if r != "operand stack is empty!" {
			t.Errorf("panic = %v, want operand stack is empty!", r)
		}
	}()
	NewOperandStack(4).PopInt()
}

// 上溢：超过 maxStack 容量必须 panic（切片越界），不允许静默扩容。
func TestOperandStackOverflowPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("超容量 Push 应 panic")
		}
	}()
	s := NewOperandStack(2)
	s.PushInt(1)
	s.PushInt(2)
	s.PushInt(3) // 越界
}
