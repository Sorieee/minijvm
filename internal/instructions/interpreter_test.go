// 解释器与指令集的测试基座（M05 阶段 0，TDD 先行）。
//
// 样式约定：全部手工构造 code 字节（不依赖 classfile/heap），
// 按「构造字节 → Loop → 断言返回值/panic 文案」三步走。阶段 2 的
// 类别单测沿用 runCode / runCodeExpectPanic 两个入口，不各自造轮子；
// 每个字节行尾注明助记符，与 factory.go 的注释风格一致。
package instructions

import (
	"fmt"
	"testing"

	"minijvm/internal/rtda"
)

// runCode 用手工字节码跑一遍 Loop：建 Thread/Frame → Loop（压帧归 Loop）。
//
// maxLocals/maxStack 相当于手填 Code 属性的两个容量字段，按被测字节码
// 的实际需要给（都从 0 起算，与 javac 产物无关，只求够用）。
func runCode(t *testing.T, code []byte, maxLocals, maxStack uint16) int {
	t.Helper()
	thread := rtda.NewThread(512)
	frame := rtda.NewFrame(thread, maxLocals, maxStack)
	return Loop(thread, frame, code)
}

// runCodeExpectPanic 跑 code 并断言它 panic，返回 panic 文案。
//
// 用于两条错误约定（除零 / 未实现 opcode）：文案必须精确匹配包 doc
// 契约——cmd 层的 -Xtest 直接把这段文案转给用户，测试锁死措辞。
func runCodeExpectPanic(t *testing.T, code []byte, maxLocals, maxStack uint16) (message string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
		}
	}()
	runCode(t, code, maxLocals, maxStack)
	t.Fatal("expected panic, none raised")
	return ""
}

// ---- 验收 #1：手工字节 iconst_1 iconst_2 iadd ireturn → 3 ----

func TestLoop_MinimalIadd(t *testing.T) {
	code := []byte{
		0x04, // iconst_1
		0x05, // iconst_2
		0x60, // iadd
		0xac, // ireturn
	}
	if got := runCode(t, code, 0, 2); got != 3 {
		t.Fatalf("1+2 = %d, want 3", got)
	}
}

// ---- 分支偏移基准：offset 相对指令自身地址，非下一条（JVMS §6.5 goto）----

func TestLoop_GotoOffsetFromOwnAddress(t *testing.T) {
	code := []byte{
		0x04,       // 0: iconst_1
		0xa7, 0x00, 0x05, // 1: goto +5 → NextPC = 1+5 = 6，跳过 4..5
		0x05, // 4: iconst_2（被跳过）
		0x60, // 5: iadd（被跳过）
		0xac, // 6: ireturn
	}
	if got := runCode(t, code, 0, 2); got != 1 {
		t.Fatalf("goto 跳转后 = %d, want 1（若偏移基准错误会得 3）", got)
	}
}

// ---- 局部变量往返：阶段 2 类别单测的样板 ----

func TestLoop_LocalRoundTrip(t *testing.T) {
	code := []byte{
		0x10, 0x2a, // bipush 42
		0x3b, // istore_0
		0x1a, // iload_0
		0xac, // ireturn
	}
	if got := runCode(t, code, 1, 2); got != 42 {
		t.Fatalf("往返 = %d, want 42", got)
	}
}

// ---- 验收 #6：整数除零报 ArithmeticException 文案（非 panic 崩溃）----

func TestLoop_DivisionByZero(t *testing.T) {
	t.Run("idiv", func(t *testing.T) {
		code := []byte{
			0x06, // iconst_3
			0x03, // iconst_0
			0x6c, // idiv
			0xac, // ireturn
		}
		msg := runCodeExpectPanic(t, code, 0, 2)
		want := "java.lang.ArithmeticException: / by zero"
		if msg != want {
			t.Fatalf("除零文案 = %q, want %q", msg, want)
		}
	})
	t.Run("irem", func(t *testing.T) {
		code := []byte{
			0x06, // iconst_3
			0x03, // iconst_0
			0x70, // irem
			0xac, // ireturn
		}
		msg := runCodeExpectPanic(t, code, 0, 2)
		want := "java.lang.ArithmeticException: / by zero"
		if msg != want {
			t.Fatalf("除零文案 = %q, want %q", msg, want)
		}
	})
}

// ---- 验收 #7：未实现 opcode 中断并报助记符（禁止静默跳过）----

func TestLoop_UnimplementedOpcode(t *testing.T) {
	code := []byte{
		0x04, // iconst_1
		0xbb, // new（M05 范围外，M06 references 包）
		0xac, // ireturn（不应到达）
	}
	msg := runCodeExpectPanic(t, code, 0, 2)
	want := "opcode 0xbb (new) not implemented"
	if msg != want {
		t.Fatalf("未实现文案 = %q, want %q", msg, want)
	}
}
