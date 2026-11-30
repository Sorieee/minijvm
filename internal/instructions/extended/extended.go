// 扩展指令（M05 只含 iinc，opcode 0x84）。
//
// iinc 是唯一「直接对局部变量做算术」的指令（其余算术都走操作数栈），
// javac 编译 int 自增/自减（i++、i--、i += n）几乎总是生成它——
// 任何带循环的 Java 方法都离不开，故 M05 必须实现（书 ch5 同范围）。
//
// wide（0xc4）可把 iinc/iload 等的索引扩展到 16 位，局部变量超过 255 个
// 才会出现，M06 随 references 一起补即可。
package extended

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// IINC 局部变量就地加常量（0x84）：locals[idx] += const。
//
// 操作数是两个 1 字节：u1 索引 + i1 有符号常量（范围 -128..127）。
// 不嵌入 base.Index8Instruction（它只有 Index 一个字段），自定义结构。
type IINC struct {
	Index uint
	Val   int8
}

// FetchOperands 读 1 字节索引 + 1 字节有符号常量。
func (instr *IINC) FetchOperands(reader *base.BytecodeReader) {
	panic("TODO(M05): not implemented")
}

// Execute 把局部变量 Index 的 int 值加上 Val（环绕语义，与 iadd 一致）。
func (instr *IINC) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }
