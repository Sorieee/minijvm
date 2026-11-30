// 类型转换指令（M05，opcode 0x85–0x93）。
//
// 语义按 JVMS §6.5：
//   - 扩展转换（i2l/i2f/i2d/l2f/l2d/f2d）：直接转换，无丢失语义可言
//     （f2d/d2l 系之外的低精度→高精度都不丢）
//   - 窄化转换（l2i/f2i/d2i/f2l/d2l/i2b/i2c/i2s）：
//   - 整数→整数（l2i/i2b/i2c/i2s）：截断低位。i2b = int8 语义、
//     i2c = uint16 语义、i2s = int16 语义
//   - 浮点→整数（f2i/d2i/f2l/d2l）：向零截断；NaN → 0；
//     超 int 范围 → 饱和到 Max/Min（**不是环绕**，JVMS 特殊规定）
package conversions

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// I2L int → long（0x85）。
type I2L struct{ base.NoOperandsInstruction }

func (instr *I2L) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// I2F int → float（0x86，可能丢精度）。
type I2F struct{ base.NoOperandsInstruction }

func (instr *I2F) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// I2D int → double（0x87，int32 精度内无损）。
type I2D struct{ base.NoOperandsInstruction }

func (instr *I2D) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// L2I long → int（0x88，截断低 32 位）。
type L2I struct{ base.NoOperandsInstruction }

func (instr *L2I) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// L2F long → float（0x89，可能丢精度）。
type L2F struct{ base.NoOperandsInstruction }

func (instr *L2F) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// L2D long → double（0x8a，可能丢精度：64 位尾数 > 53）。
type L2D struct{ base.NoOperandsInstruction }

func (instr *L2D) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// F2I float → int（0x8b，向零截断；NaN→0；越界饱和到 ±MaxInt32）。
type F2I struct{ base.NoOperandsInstruction }

func (instr *F2I) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// F2L float → long（0x8c，同上饱和到 ±MaxInt64）。
type F2L struct{ base.NoOperandsInstruction }

func (instr *F2L) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// F2D float → double（0x8d，无损）。
type F2D struct{ base.NoOperandsInstruction }

func (instr *F2D) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// D2I double → int（0x8e，截断；NaN→0；越界饱和）。
type D2I struct{ base.NoOperandsInstruction }

func (instr *D2I) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// D2L double → long（0x8f，同上）。
type D2L struct{ base.NoOperandsInstruction }

func (instr *D2L) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// D2F double → float（0x90，可能丢精度；越界 → ±Inf）。
type D2F struct{ base.NoOperandsInstruction }

func (instr *D2F) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// I2B int → byte（0x91，int8 截断语义，符号扩展回 int32）。
type I2B struct{ base.NoOperandsInstruction }

func (instr *I2B) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// I2C int → char（0x92，uint16 截断语义，零扩展回 int32）。
type I2C struct{ base.NoOperandsInstruction }

func (instr *I2C) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// I2S int → short（0x93，int16 截断语义，符号扩展回 int32）。
type I2S struct{ base.NoOperandsInstruction }

func (instr *I2S) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }
