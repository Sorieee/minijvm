// BytecodeReader 单测（M05 任务 1）：多字节大端组装、符号扩展、PC 推进。
//
// 这些语义是分支偏移（Int16）与 switch（Int32）的取指地基，写错只会
// 在解释器层暴露成诡异的跳转错误，所以在 base 层锁死。
package base

import "testing"

func TestBytecodeReader_Reset(t *testing.T) {
	reader := &BytecodeReader{}
	reader.Reset([]byte{0x01, 0x02}, 1)
	if reader.PC != 1 {
		t.Fatalf("Reset 后 PC = %d, want 1", reader.PC)
	}
}

func TestBytecodeReader_SingleByte(t *testing.T) {
	reader := &BytecodeReader{}
	reader.Reset([]byte{0xFE, 0x7F}, 0)
	if got := reader.ReadInt8(); got != -2 { // 0xFE 符号扩展
		t.Fatalf("ReadInt8 = %d, want -2", got)
	}
	if got := reader.ReadUint8(); got != 0x7F {
		t.Fatalf("ReadUint8 = %#x, want 0x7F", got)
	}
	if reader.PC != 2 {
		t.Fatalf("读 2 字节后 PC = %d, want 2", reader.PC)
	}
}

func TestBytecodeReader_Int16(t *testing.T) {
	reader := &BytecodeReader{}
	// 0x1234 正常大端；0xFFFD 符号扩展为 -3（负分支偏移的真实形态）
	reader.Reset([]byte{0x12, 0x34, 0xFF, 0xFD}, 0)
	if got := reader.ReadInt16(); got != 0x1234 {
		t.Fatalf("ReadInt16 = %#04x, want 0x1234", got)
	}
	if got := reader.ReadInt16(); got != -3 {
		t.Fatalf("ReadInt16 = %d, want -3", got)
	}
	if reader.PC != 4 {
		t.Fatalf("读 2 次 Int16 后 PC = %d, want 4", reader.PC)
	}
}

func TestBytecodeReader_Uint16(t *testing.T) {
	reader := &BytecodeReader{}
	reader.Reset([]byte{0xAB, 0xCD}, 0)
	if got := reader.ReadUint16(); got != 0xABCD {
		t.Fatalf("ReadUint16 = %#04x, want 0xABCD", got)
	}
}

func TestBytecodeReader_Int32(t *testing.T) {
	reader := &BytecodeReader{}
	// 0xFFFFFFFD → -3（switch 偏移表的负数形态）；0x01020304 大端顺序
	reader.Reset([]byte{0xFF, 0xFF, 0xFF, 0xFD, 0x01, 0x02, 0x03, 0x04}, 0)
	if got := reader.ReadInt32(); got != -3 {
		t.Fatalf("ReadInt32 = %d, want -3", got)
	}
	if got := reader.ReadInt32(); got != 0x01020304 {
		t.Fatalf("ReadInt32 = %#08x, want 0x01020304", got)
	}
	if reader.PC != 8 {
		t.Fatalf("读 2 次 Int32 后 PC = %d, want 8", reader.PC)
	}
}

func TestBytecodeReader_Int32s(t *testing.T) {
	reader := &BytecodeReader{}
	// tableswitch 匹配表形态：连续 n 个 u4
	reader.Reset([]byte{0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 3}, 0)
	got := reader.ReadInt32s(3)
	want := []int32{1, 2, 3}
	if len(got) != len(want) {
		t.Fatalf("ReadInt32s 长度 = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ReadInt32s[%d] = %d, want %d", i, got[i], want[i])
		}
	}
	if reader.PC != 12 {
		t.Fatalf("ReadInt32s(3) 后 PC = %d, want 12", reader.PC)
	}

	reader.Reset(nil, 0)
	if got := reader.ReadInt32s(0); len(got) != 0 {
		t.Fatalf("ReadInt32s(0) = %v, want 空切片", got)
	}
}

func TestBytecodeReader_Int64(t *testing.T) {
	reader := &BytecodeReader{}
	// -3 = 0xFFFFFFFFFFFFFFFD（负数要求全 64 位符号扩展，防高位字节丢失）
	reader.Reset([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFD}, 0)
	if got := reader.ReadInt64(); got != -3 {
		t.Fatalf("ReadInt64 = %d, want -3", got)
	}
	if reader.PC != 8 {
		t.Fatalf("ReadInt64 后 PC = %d, want 8", reader.PC)
	}
	// 0x0123456789ABCDEF：8 字节大端组装顺序
	reader.Reset([]byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xAB, 0xCD, 0xEF}, 0)
	const want int64 = 0x0123456789ABCDEF
	if got := reader.ReadInt64(); got != want {
		t.Fatalf("ReadInt64 = %#016x, want %#016x", got, want)
	}
}
