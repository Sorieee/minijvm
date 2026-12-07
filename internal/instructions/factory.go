// opcode 查表工厂（M05 任务 3，对应书 5.4 节）。
package instructions

import (
	"fmt"

	"minijvm/internal/instructions/base"
	"minijvm/internal/instructions/comparisons"
	"minijvm/internal/instructions/constants"
	"minijvm/internal/instructions/control"
	"minijvm/internal/instructions/conversions"
	"minijvm/internal/instructions/extended"
	"minijvm/internal/instructions/loads"
	"minijvm/internal/instructions/math"
	"minijvm/internal/instructions/returns"
	"minijvm/internal/instructions/stack"
	"minijvm/internal/instructions/stores"
	"minijvm/internal/rtda"
)

// NewInstruction 按 opcode 构造对应指令实例（fetch-decode 的 decode 步）。
//
// 巨型 switch 对照 JVMS §6.2 指令总表，每个 case 一行、行尾注明助记符。
// M05 范围 = 202 条中的约 90 条纯计算指令；invoke/new 等 references 类
// opcode 落到 default，由 UnimplementedInstruction 在 Execute 时中断报
// 助记符——**禁止静默跳过**：宁可停下来，也不能错着跑。
func NewInstruction(opcode byte) base.Instruction {
	switch opcode {
	// ---- constants：常量压栈（0x00–0x11）----
	case 0x00:
		return &constants.NOP{} // nop
	case 0x01:
		return &constants.ACONST_NULL{} // aconst_null
	case 0x02:
		return &constants.ICONST_M1{} // iconst_m1
	case 0x03:
		return &constants.ICONST_0{} // iconst_0
	case 0x04:
		return &constants.ICONST_1{} // iconst_1
	case 0x05:
		return &constants.ICONST_2{} // iconst_2
	case 0x06:
		return &constants.ICONST_3{} // iconst_3
	case 0x07:
		return &constants.ICONST_4{} // iconst_4
	case 0x08:
		return &constants.ICONST_5{} // iconst_5
	case 0x09:
		return &constants.LCONST_0{} // lconst_0
	case 0x0a:
		return &constants.LCONST_1{} // lconst_1
	case 0x0b:
		return &constants.FCONST_0{} // fconst_0
	case 0x0c:
		return &constants.FCONST_1{} // fconst_1
	case 0x0d:
		return &constants.FCONST_2{} // fconst_2
	case 0x0e:
		return &constants.DCONST_0{} // dconst_0
	case 0x0f:
		return &constants.DCONST_1{} // dconst_1
	case 0x10:
		return &constants.BIPUSH{} // bipush
	case 0x11:
		return &constants.SIPUSH{} // sipush

	// ---- loads：局部变量表 → 栈（0x15–0x2d；ldc 系 0x12–0x14 归 M06）----
	case 0x15:
		return &loads.ILOAD{} // iload
	case 0x16:
		return &loads.LLOAD{} // lload
	case 0x17:
		return &loads.FLOAD{} // fload
	case 0x18:
		return &loads.DLOAD{} // dload
	case 0x19:
		return &loads.ALOAD{} // aload
	case 0x1a:
		return &loads.ILOAD_0{} // iload_0
	case 0x1b:
		return &loads.ILOAD_1{} // iload_1
	case 0x1c:
		return &loads.ILOAD_2{} // iload_2
	case 0x1d:
		return &loads.ILOAD_3{} // iload_3
	case 0x1e:
		return &loads.LLOAD_0{} // lload_0
	case 0x1f:
		return &loads.LLOAD_1{} // lload_1
	case 0x20:
		return &loads.LLOAD_2{} // lload_2
	case 0x21:
		return &loads.LLOAD_3{} // lload_3
	case 0x22:
		return &loads.FLOAD_0{} // fload_0
	case 0x23:
		return &loads.FLOAD_1{} // fload_1
	case 0x24:
		return &loads.FLOAD_2{} // fload_2
	case 0x25:
		return &loads.FLOAD_3{} // fload_3
	case 0x26:
		return &loads.DLOAD_0{} // dload_0
	case 0x27:
		return &loads.DLOAD_1{} // dload_1
	case 0x28:
		return &loads.DLOAD_2{} // dload_2
	case 0x29:
		return &loads.DLOAD_3{} // dload_3
	case 0x2a:
		return &loads.ALOAD_0{} // aload_0
	case 0x2b:
		return &loads.ALOAD_1{} // aload_1
	case 0x2c:
		return &loads.ALOAD_2{} // aload_2
	case 0x2d:
		return &loads.ALOAD_3{} // aload_3

	// ---- stores：栈 → 局部变量表（0x36–0x4e）----
	case 0x36:
		return &stores.ISTORE{} // istore
	case 0x37:
		return &stores.LSTORE{} // lstore
	case 0x38:
		return &stores.FSTORE{} // fstore
	case 0x39:
		return &stores.DSTORE{} // dstore
	case 0x3a:
		return &stores.ASTORE{} // astore
	case 0x3b:
		return &stores.ISTORE_0{} // istore_0
	case 0x3c:
		return &stores.ISTORE_1{} // istore_1
	case 0x3d:
		return &stores.ISTORE_2{} // istore_2
	case 0x3e:
		return &stores.ISTORE_3{} // istore_3
	case 0x3f:
		return &stores.LSTORE_0{} // lstore_0
	case 0x40:
		return &stores.LSTORE_1{} // lstore_1
	case 0x41:
		return &stores.LSTORE_2{} // lstore_2
	case 0x42:
		return &stores.LSTORE_3{} // lstore_3
	case 0x43:
		return &stores.FSTORE_0{} // fstore_0
	case 0x44:
		return &stores.FSTORE_1{} // fstore_1
	case 0x45:
		return &stores.FSTORE_2{} // fstore_2
	case 0x46:
		return &stores.FSTORE_3{} // fstore_3
	case 0x47:
		return &stores.DSTORE_0{} // dstore_0
	case 0x48:
		return &stores.DSTORE_1{} // dstore_1
	case 0x49:
		return &stores.DSTORE_2{} // dstore_2
	case 0x4a:
		return &stores.DSTORE_3{} // dstore_3
	case 0x4b:
		return &stores.ASTORE_0{} // astore_0
	case 0x4c:
		return &stores.ASTORE_1{} // astore_1
	case 0x4d:
		return &stores.ASTORE_2{} // astore_2
	case 0x4e:
		return &stores.ASTORE_3{} // astore_3

	// ---- stack：栈操作（0x57–0x5f）----
	case 0x57:
		return &stack.POP{} // pop
	case 0x58:
		return &stack.POP2{} // pop2
	case 0x59:
		return &stack.DUP{} // dup
	case 0x5a:
		return &stack.DUP_X1{} // dup_x1
	case 0x5b:
		return &stack.DUP_X2{} // dup_x2
	case 0x5c:
		return &stack.DUP2{} // dup2
	case 0x5d:
		return &stack.DUP2_X1{} // dup2_x1
	case 0x5e:
		return &stack.DUP2_X2{} // dup2_x2
	case 0x5f:
		return &stack.SWAP{} // swap

	// ---- math：算术/移位/位运算（0x60–0x83）----
	case 0x60:
		return &math.IADD{} // iadd
	case 0x61:
		return &math.LADD{} // ladd
	case 0x62:
		return &math.FADD{} // fadd
	case 0x63:
		return &math.DADD{} // dadd
	case 0x64:
		return &math.ISUB{} // isub
	case 0x65:
		return &math.LSUB{} // lsub
	case 0x66:
		return &math.FSUB{} // fsub
	case 0x67:
		return &math.DSUB{} // dsub
	case 0x68:
		return &math.IMUL{} // imul
	case 0x69:
		return &math.LMUL{} // lmul
	case 0x6a:
		return &math.FMUL{} // fmul
	case 0x6b:
		return &math.DMUL{} // dmul
	case 0x6c:
		return &math.IDIV{} // idiv
	case 0x6d:
		return &math.LDIV{} // ldiv
	case 0x6e:
		return &math.FDIV{} // fdiv
	case 0x6f:
		return &math.DDIV{} // ddiv
	case 0x70:
		return &math.IREM{} // irem
	case 0x71:
		return &math.LREM{} // lrem
	case 0x72:
		return &math.FREM{} // frem
	case 0x73:
		return &math.DREM{} // drem
	case 0x74:
		return &math.INEG{} // ineg
	case 0x75:
		return &math.LNEG{} // lneg
	case 0x76:
		return &math.FNEG{} // fneg
	case 0x77:
		return &math.DNEG{} // dneg
	case 0x78:
		return &math.ISHL{} // ishl
	case 0x79:
		return &math.LSHL{} // lshl
	case 0x7a:
		return &math.ISHR{} // ishr
	case 0x7b:
		return &math.LSHR{} // lshr
	case 0x7c:
		return &math.IUSHR{} // iushr
	case 0x7d:
		return &math.LUSHR{} // lushr
	case 0x7e:
		return &math.IAND{} // iand
	case 0x7f:
		return &math.LAND{} // land
	case 0x80:
		return &math.IOR{} // ior
	case 0x81:
		return &math.LOR{} // lor
	case 0x82:
		return &math.IXOR{} // ixor
	case 0x83:
		return &math.LXOR{} // lxor

	// ---- extended：iinc（0x84；wide 0xc4 形态随 M06 补）----
	case 0x84:
		return &extended.IINC{} // iinc

	// ---- conversions：类型转换（0x85–0x93）----
	case 0x85:
		return &conversions.I2L{} // i2l
	case 0x86:
		return &conversions.I2F{} // i2f
	case 0x87:
		return &conversions.I2D{} // i2d
	case 0x88:
		return &conversions.L2I{} // l2i
	case 0x89:
		return &conversions.L2F{} // l2f
	case 0x8a:
		return &conversions.L2D{} // l2d
	case 0x8b:
		return &conversions.F2I{} // f2i
	case 0x8c:
		return &conversions.F2L{} // f2l
	case 0x8d:
		return &conversions.F2D{} // f2d
	case 0x8e:
		return &conversions.D2I{} // d2i
	case 0x8f:
		return &conversions.D2L{} // d2l
	case 0x90:
		return &conversions.D2F{} // d2f
	case 0x91:
		return &conversions.I2B{} // i2b
	case 0x92:
		return &conversions.I2C{} // i2c
	case 0x93:
		return &conversions.I2S{} // i2s

	// ---- comparisons：比较与分支（0x94–0xa4；if_acmp 系 0xa5/0xa6 随 M06）----
	case 0x94:
		return &comparisons.LCMP{} // lcmp
	case 0x95:
		return &comparisons.FCMPL{} // fcmpl
	case 0x96:
		return &comparisons.FCMPG{} // fcmpg
	case 0x97:
		return &comparisons.DCMPL{} // dcmpl
	case 0x98:
		return &comparisons.DCMPG{} // dcmpg
	case 0x99:
		return &comparisons.IFEQ{} // ifeq
	case 0x9a:
		return &comparisons.IFNE{} // ifne
	case 0x9b:
		return &comparisons.IFLT{} // iflt
	case 0x9c:
		return &comparisons.IFGE{} // ifge
	case 0x9d:
		return &comparisons.IFGT{} // ifgt
	case 0x9e:
		return &comparisons.IFLE{} // ifle
	case 0x9f:
		return &comparisons.IF_ICMP_EQ{} // if_icmpeq
	case 0xa0:
		return &comparisons.IF_ICMP_NE{} // if_icmpne
	case 0xa1:
		return &comparisons.IF_ICMP_LT{} // if_icmplt
	case 0xa2:
		return &comparisons.IF_ICMP_GE{} // if_icmpge
	case 0xa3:
		return &comparisons.IF_ICMP_GT{} // if_icmpgt
	case 0xa4:
		return &comparisons.IF_ICMP_LE{} // if_icmple

	// ---- control：跳转（0xa7/0xaa/0xab；jsr/ret 0xa8/0xa9 不实现）----
	case 0xa7:
		return &control.GOTO{} // goto
	case 0xaa:
		return &control.TABLESWITCH{} // tableswitch
	case 0xab:
		return &control.LOOKUPSWITCH{} // lookupswitch

	// ---- returns：返回（0xac–0xb1）----
	case 0xac:
		return &returns.IRETURN{} // ireturn
	case 0xad:
		return &returns.LRETURN{} // lreturn
	case 0xae:
		return &returns.FRETURN{} // freturn
	case 0xaf:
		return &returns.DRETURN{} // dreturn
	case 0xb0:
		return &returns.ARETURN{} // areturn
	case 0xb1:
		return &returns.RETURN{} // return

	default:
		mnemonic, ok := Mnemonics[opcode]
		if !ok {
			mnemonic = "unknown" // §6.2 未分配的 opcode（0xcb–0xfd）
		}
		return &UnimplementedInstruction{Op: opcode, Mnemonic: mnemonic}
	}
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

// Mnemonics 是 opcode → 助记符的完整对照表（JVMS §6.2 全表：202 条指令
// + 3 条保留码），供 UnimplementedInstruction 报错与调试输出使用——
// 这样 M06 之后的未实现指令（invoke/new 等）也能报出准确助记符。
// §6.2 未分配的 0xcb–0xfd 不在表内，default 分支兜底为 "unknown"。
var Mnemonics = map[byte]string{
	// 常量（0x00–0x11）
	0x00: "nop",
	0x01: "aconst_null",
	0x02: "iconst_m1",
	0x03: "iconst_0",
	0x04: "iconst_1",
	0x05: "iconst_2",
	0x06: "iconst_3",
	0x07: "iconst_4",
	0x08: "iconst_5",
	0x09: "lconst_0",
	0x0a: "lconst_1",
	0x0b: "fconst_0",
	0x0c: "fconst_1",
	0x0d: "fconst_2",
	0x0e: "dconst_0",
	0x0f: "dconst_1",
	0x10: "bipush",
	0x11: "sipush",
	// 加载 / ldc（0x12–0x2d）
	0x12: "ldc",
	0x13: "ldc_w",
	0x14: "ldc2_w",
	0x15: "iload",
	0x16: "lload",
	0x17: "fload",
	0x18: "dload",
	0x19: "aload",
	0x1a: "iload_0",
	0x1b: "iload_1",
	0x1c: "iload_2",
	0x1d: "iload_3",
	0x1e: "lload_0",
	0x1f: "lload_1",
	0x20: "lload_2",
	0x21: "lload_3",
	0x22: "fload_0",
	0x23: "fload_1",
	0x24: "fload_2",
	0x25: "fload_3",
	0x26: "dload_0",
	0x27: "dload_1",
	0x28: "dload_2",
	0x29: "dload_3",
	0x2a: "aload_0",
	0x2b: "aload_1",
	0x2c: "aload_2",
	0x2d: "aload_3",
	// 数组加载（0x2e–0x35，M13）
	0x2e: "iaload",
	0x2f: "laload",
	0x30: "faload",
	0x31: "daload",
	0x32: "aaload",
	0x33: "baload",
	0x34: "caload",
	0x35: "saload",
	// 存储（0x36–0x4e）
	0x36: "istore",
	0x37: "lstore",
	0x38: "fstore",
	0x39: "dstore",
	0x3a: "astore",
	0x3b: "istore_0",
	0x3c: "istore_1",
	0x3d: "istore_2",
	0x3e: "istore_3",
	0x3f: "lstore_0",
	0x40: "lstore_1",
	0x41: "lstore_2",
	0x42: "lstore_3",
	0x43: "fstore_0",
	0x44: "fstore_1",
	0x45: "fstore_2",
	0x46: "fstore_3",
	0x47: "dstore_0",
	0x48: "dstore_1",
	0x49: "dstore_2",
	0x4a: "dstore_3",
	0x4b: "astore_0",
	0x4c: "astore_1",
	0x4d: "astore_2",
	0x4e: "astore_3",
	// 数组存储（0x4f–0x56，M13）
	0x4f: "iastore",
	0x50: "lastore",
	0x51: "fastore",
	0x52: "dastore",
	0x53: "aastore",
	0x54: "bastore",
	0x55: "castore",
	0x56: "sastore",
	// 栈操作（0x57–0x5f）
	0x57: "pop",
	0x58: "pop2",
	0x59: "dup",
	0x5a: "dup_x1",
	0x5b: "dup_x2",
	0x5c: "dup2",
	0x5d: "dup2_x1",
	0x5e: "dup2_x2",
	0x5f: "swap",
	// 算术/移位/位运算（0x60–0x83）
	0x60: "iadd",
	0x61: "ladd",
	0x62: "fadd",
	0x63: "dadd",
	0x64: "isub",
	0x65: "lsub",
	0x66: "fsub",
	0x67: "dsub",
	0x68: "imul",
	0x69: "lmul",
	0x6a: "fmul",
	0x6b: "dmul",
	0x6c: "idiv",
	0x6d: "ldiv",
	0x6e: "fdiv",
	0x6f: "ddiv",
	0x70: "irem",
	0x71: "lrem",
	0x72: "frem",
	0x73: "drem",
	0x74: "ineg",
	0x75: "lneg",
	0x76: "fneg",
	0x77: "dneg",
	0x78: "ishl",
	0x79: "lshl",
	0x7a: "ishr",
	0x7b: "lshr",
	0x7c: "iushr",
	0x7d: "lushr",
	0x7e: "iand",
	0x7f: "land",
	0x80: "ior",
	0x81: "lor",
	0x82: "ixor",
	0x83: "lxor",
	// iinc / 转换（0x84–0x93）
	0x84: "iinc",
	0x85: "i2l",
	0x86: "i2f",
	0x87: "i2d",
	0x88: "l2i",
	0x89: "l2f",
	0x8a: "l2d",
	0x8b: "f2i",
	0x8c: "f2l",
	0x8d: "f2d",
	0x8e: "d2i",
	0x8f: "d2l",
	0x90: "d2f",
	0x91: "i2b",
	0x92: "i2c",
	0x93: "i2s",
	// 比较与分支（0x94–0xa6）
	0x94: "lcmp",
	0x95: "fcmpl",
	0x96: "fcmpg",
	0x97: "dcmpl",
	0x98: "dcmpg",
	0x99: "ifeq",
	0x9a: "ifne",
	0x9b: "iflt",
	0x9c: "ifge",
	0x9d: "ifgt",
	0x9e: "ifle",
	0x9f: "if_icmpeq",
	0xa0: "if_icmpne",
	0xa1: "if_icmplt",
	0xa2: "if_icmpge",
	0xa3: "if_icmpgt",
	0xa4: "if_icmple",
	0xa5: "if_acmpeq",
	0xa6: "if_acmpne",
	// 控制流（0xa7–0xab）
	0xa7: "goto",
	0xa8: "jsr",
	0xa9: "ret",
	0xaa: "tableswitch",
	0xab: "lookupswitch",
	// 返回（0xac–0xb1）
	0xac: "ireturn",
	0xad: "lreturn",
	0xae: "freturn",
	0xaf: "dreturn",
	0xb0: "areturn",
	0xb1: "return",
	// references（0xb2–0xc3，M06/M07/M09）
	0xb2: "getstatic",
	0xb3: "putstatic",
	0xb4: "getfield",
	0xb5: "putfield",
	0xb6: "invokevirtual",
	0xb7: "invokespecial",
	0xb8: "invokestatic",
	0xb9: "invokeinterface",
	0xba: "invokedynamic",
	0xbb: "new",
	0xbc: "newarray",
	0xbd: "anewarray",
	0xbe: "arraylength",
	0xbf: "athrow",
	0xc0: "checkcast",
	0xc1: "instanceof",
	0xc2: "monitorenter",
	0xc3: "monitorexit",
	// wide / 扩展控制流（0xc4–0xc9）
	0xc4: "wide",
	0xc5: "multianewarray",
	0xc6: "ifnull",
	0xc7: "ifnonnull",
	0xc8: "goto_w",
	0xc9: "jsr_w",
	// 保留码（JVMS §6.2 尾注）
	0xca: "breakpoint",
	0xfe: "impdep1",
	0xff: "impdep2",
}
