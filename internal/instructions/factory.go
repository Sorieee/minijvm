// opcode 查表工厂（M05 任务 3，对应书 5.4 节）。
package instructions

import (
	"fmt"

	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// NewInstruction 按 opcode 构造对应指令实例（fetch-decode 的 decode 步）。
//
// 实现：巨型 switch，每个 case 一行，行尾注明助记符（对照 JVMS §6.2）：
//
//	case 0x00:
//		return &constants.NOP{}                       // nop
//	case 0x60:
//		return &math.IADD{}                           // iadd
//
// **禁止静默跳过未知 opcode**：default 必须返回 UnimplementedInstruction，
// 让解释器在 Execute 时带着助记符中断——宁可停下来，也不能错着跑。
func NewInstruction(opcode byte) base.Instruction {
	panic("TODO(M05): not implemented")
}

// UnimplementedInstruction 是「尚未实现」的占位指令。
//
// 语义：decode 阶段构造它不报错（不影响 FetchOperands 的 NextPC 推进），
// Execute 时带着 opcode 与助记符 panic，解释器中断——错误必须在
// 它真正被执行的时刻发生，而不是 decode 时刻（否则拿不到现场信息）。
type UnimplementedInstruction struct {
	Op       byte   // opcode
	Mnemonic string // 助记符，如 "iadd"
}

// FetchOperands 空实现（未实现指令不消费操作数字节）。
func (instr *UnimplementedInstruction) FetchOperands(reader *base.BytecodeReader) {}

// Execute 中断并报告未实现的指令。
func (instr *UnimplementedInstruction) Execute(frame *rtda.Frame) {
	panic(fmt.Sprintf("opcode 0x%02x (%s) not implemented", instr.Op, instr.Mnemonic))
}

// Mnemonics 是 opcode → 助记符的对照表（JVMS §6.2 的 M05 子集），
// 供 UnimplementedInstruction 与调试输出使用；实现 factory 时逐步补全。
var Mnemonics = map[byte]string{
	0x00: "nop",
	0x60: "iadd",
	// TODO(M05): 补全 M05 范围的助记符
}
