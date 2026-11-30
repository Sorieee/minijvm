// 控制流指令（M05，opcode 0xa7 / 0xaa / 0xab）。
//
// GOTO 无条件跳转；TABLESWITCH / LOOKUPSWITCH 是 switch 的两种编译形态
// （连续 case → 表驱动，稀疏 case → 二分查找键表）。
//
// switch 是全包最难写的指令（见里程碑文档「内存布局」图）：
//   - 操作数从「相对方法 code 起始的 4 字节对齐位置」开始——FetchOperands
//     需要知道指令自身地址，所以这两个指令不嵌入 BranchInstruction，
//     而是自带 Offset() int / FetchOperands(reader, opcodeOffset int) ？
//
// 实现方案（书 ch5 的做法）：FetchOperands 无法拿到当前指令地址
// （接口签名只有 reader），所以对齐 padding 的处理放在解释器侧：
// 构造 reader 时先 Skip 到对齐位置，或指令结构里记录一个基准。
// 骨架按书的方式：解释器给 reader.Reset(code, pc) 后，
// FetchOperands 内部按「(reader.PC 向上对齐到 4 的倍数 —— 前提是
// 方法 code 起始已对齐，从 pc 对齐等价)」处理。两个约定必须一起看，
// 实现时以对拍测试为准（tests/java/arith/SwitchTest）。
//
// 所有跳转偏移都相对「指令自身地址」，最终落到 frame.NextPC。
package control

import (
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// GOTO 无条件跳转（0xa7）。
type GOTO struct{ base.BranchInstruction }

func (instr *GOTO) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// TABLESWITCH 连续 case 的表驱动跳转（0xaa）。
//
// 操作数：padding(0..3) + default(i4) + low(i4) + high(i4) +
// (high-low+1) 个 i4 偏移。idx 落在 [low,high] → 偏移表[idx-low]，
// 否则 default。偏移基准 = tableswitch 指令自身地址。
type TABLESWITCH struct {
	Default     int32
	Low         int32
	High        int32
	JumpOffsets []int32
}

func (instr *TABLESWITCH) FetchOperands(reader *base.BytecodeReader) {
	panic("TODO(M05): not implemented")
}

func (instr *TABLESWITCH) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }

// LOOKUPSWITCH 稀疏 case 的键值查找跳转（0xab）。
//
// 操作数：padding(0..3) + default(i4) + npairs(i4) + npairs 个
// (match i4, offset i4) 对，match 按升序排列（实现可用线性或二分）。
type LOOKUPSWITCH struct {
	Default      int32
	NPairs       int32
	MatchOffsets []MatchOffset
}

// MatchOffset 是 LOOKUPSWITCH 的一对 (匹配值, 偏移)。
type MatchOffset struct {
	Match  int32
	Offset int32
}

func (instr *LOOKUPSWITCH) FetchOperands(reader *base.BytecodeReader) {
	panic("TODO(M05): not implemented")
}

func (instr *LOOKUPSWITCH) Execute(frame *rtda.Frame) { panic("TODO(M05): not implemented") }
