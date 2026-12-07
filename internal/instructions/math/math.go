// 算术指令（M05，opcode 0x60–0x83）。
//
// 语义规范（里程碑文档「math 细节」+ JVMS §6.5）：
//   - int 按 int32 环绕、long 按 int64 环绕（Go 原生行为一致，不做任何
//     溢出检查——JVM 的溢出就是静默环绕）
//   - 除法/取余向零截断（Go `/`、`%` 天然一致）
//   - 除零：idiv/irem/ldiv/lrem 必须显式检查除数为 0，panic 文案
//     "java.lang.ArithmeticException: / by zero"（Go 原生除零 panic 的
//     文案不可读；M09 换真异常对象）。注意 Go 的 % 对负数与 Java 一致
//     （取余符号跟被除数），不用额外处理
//   - 浮点 div/rem 不检查除零（IEEE 754：±Inf/NaN，照 Go 原生行为）
//   - 移位：ishr/iushr/shl 位移量取低 5 位（& 0x1f）；long 取低 6 位
//     （& 0x3f）。iushr 用 uint32 转换做逻辑右移（负数补 0 不补 1）
//
// 弹栈顺序：二元运算 val2 先弹、val1 后弹，结果是 val1 <op> val2
// （sub/div/rem/shl/shr/ushr/and/or/xor 都不满足交换律，别写反）。
package math

import (
	"math"
	"minijvm/internal/instructions/base"
	"minijvm/internal/rtda"
)

// ---- 加法（0x60–0x63）----

// IADD int 加法（0x60）：val2 ← 弹、val1 ← 弹，压 val1+val2。
type IADD struct{ base.NoOperandsInstruction }

func (instr *IADD) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 + val2)
}

// LADD long 加法（0x61）。
type LADD struct{ base.NoOperandsInstruction }

func (instr *LADD) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopLong()
	val1 := stack.PopLong()
	stack.PushLong(val1 + val2)
}

// FADD float 加法（0x62）。
type FADD struct{ base.NoOperandsInstruction }

func (instr *FADD) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopFloat()
	val1 := stack.PopFloat()
	stack.PushFloat(val1 + val2)
}

// DADD double 加法（0x63）。
type DADD struct{ base.NoOperandsInstruction }

func (instr *DADD) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopDouble()
	val1 := stack.PopDouble()
	stack.PushDouble(val1 + val2)
}

// ---- 减法（0x64–0x67）----

// ISUB int 减法（0x64）：val1 - val2。
type ISUB struct{ base.NoOperandsInstruction }

func (instr *ISUB) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 - val2)
}

// LSUB long 减法（0x65）。
type LSUB struct{ base.NoOperandsInstruction }

func (instr *LSUB) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopLong()
	val1 := stack.PopLong()
	stack.PushLong(val1 - val2)
}

// FSUB float 减法（0x66）。
type FSUB struct{ base.NoOperandsInstruction }

func (instr *FSUB) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopFloat()
	val1 := stack.PopFloat()
	stack.PushFloat(val1 - val2)
}

// DSUB double 减法（0x67）。
type DSUB struct{ base.NoOperandsInstruction }

func (instr *DSUB) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopDouble()
	val1 := stack.PopDouble()
	stack.PushDouble(val1 - val2)
}

// ---- 乘法（0x68–0x6b）----

// IMUL int 乘法（0x68）。
type IMUL struct{ base.NoOperandsInstruction }

func (instr *IMUL) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 * val2)
}

// LMUL long 乘法（0x69）。
type LMUL struct{ base.NoOperandsInstruction }

func (instr *LMUL) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopLong()
	val1 := stack.PopLong()
	stack.PushLong(val1 * val2)
}

// FMUL float 乘法（0x6a）。
type FMUL struct{ base.NoOperandsInstruction }

func (instr *FMUL) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopFloat()
	val1 := stack.PopFloat()
	stack.PushFloat(val1 * val2)
}

// DMUL double 乘法（0x6b）。
type DMUL struct{ base.NoOperandsInstruction }

func (instr *DMUL) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopDouble()
	val1 := stack.PopDouble()
	stack.PushDouble(val1 * val2)
}

// ---- 除法（0x6c–0x6f；整数除零 → ArithmeticException 文案）----

// IDIV int 除法（0x6c）。注意 MinInt32 / -1 会环绕回 MinInt32（Java 语义，
// Go 一致），不算除零错误。
type IDIV struct{ base.NoOperandsInstruction }

func (instr *IDIV) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 / val2)
}

// LDIV long 除法（0x6d）。
type LDIV struct{ base.NoOperandsInstruction }

func (instr *LDIV) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopLong()
	val1 := stack.PopLong()
	stack.PushLong(val1 / val2)
}

// FDIV float 除法（0x6e）。
type FDIV struct{ base.NoOperandsInstruction }

func (instr *FDIV) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopFloat()
	val1 := stack.PopFloat()
	stack.PushFloat(val1 / val2)
}

// DDIV double 除法（0x6f）。
type DDIV struct{ base.NoOperandsInstruction }

func (instr *DDIV) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopDouble()
	val1 := stack.PopDouble()
	stack.PushDouble(val1 / val2)
}

// ---- 取余（0x70–0x73；整数除零 → ArithmeticException 文案）----

// IREM int 取余（0x70）：结果符号跟被除数 val1（Java 与 Go % 一致）。
type IREM struct{ base.NoOperandsInstruction }

func (instr *IREM) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 % val2)
}

// LREM long 取余（0x71）。
type LREM struct{ base.NoOperandsInstruction }

func (instr *LREM) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopLong()
	val1 := stack.PopLong()
	stack.PushLong(val1 % val2)
}

// FREM float 取余（0x72）。
type FREM struct{ base.NoOperandsInstruction }

func (instr *FREM) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopFloat()
	val1 := stack.PopFloat()
	stack.PushFloat(float32(math.Mod(float64(val1), float64(val2))))
}

// DREM double 取余（0x73）。
type DREM struct{ base.NoOperandsInstruction }

func (instr *DREM) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopDouble()
	val1 := stack.PopDouble()
	stack.PushDouble(math.Mod(val1, val2))
}

// ---- 取负（0x74–0x77）----

// INEG int 取负（0x74）。注意 MinInt32 取负环绕回 MinInt32。
type INEG struct{ base.NoOperandsInstruction }

func (instr *INEG) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val := stack.PopInt()
	stack.PushInt(-val)
}

// LNEG long 取负（0x75）。
type LNEG struct{ base.NoOperandsInstruction }

func (instr *LNEG) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val := stack.PopLong()
	stack.PushLong(-val)
}

// FNEG float 取负（0x76）。
type FNEG struct{ base.NoOperandsInstruction }

func (instr *FNEG) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val := stack.PopFloat()
	stack.PushFloat(-val)
}

// DNEG double 取负（0x77）。
type DNEG struct{ base.NoOperandsInstruction }

func (instr *DNEG) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val := stack.PopDouble()
	stack.PushDouble(-val)
}

// ---- 移位（0x78–0x7d；掩码：int 5 位 / long 6 位）----

// ISHL int 左移（0x78）：val1 << (val2 & 0x1f)。
type ISHL struct{ base.NoOperandsInstruction }

func (instr *ISHL) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 << (val2 & 0x1f))
}

// LSHL long 左移（0x79）：val1 << (val2 & 0x3f)，位移量来自弹出的 int。
type LSHL struct{ base.NoOperandsInstruction }

func (instr *LSHL) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopLong()
	stack.PushLong(val1 << (val2 & 0x3f))
}

// ISHR int 算术右移（0x7a）：负数高位补 1。
type ISHR struct{ base.NoOperandsInstruction }

func (instr *ISHR) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 >> (val2 & 0x1f))
}

// LSHR long 算术右移（0x7b）。
type LSHR struct{ base.NoOperandsInstruction }

func (instr *LSHR) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopLong()
	stack.PushLong(val1 >> (val2 & 0x3f))
}

// IUSHR int 逻辑右移（0x7c）：先转 uint32 再移，负数高位补 0。
type IUSHR struct{ base.NoOperandsInstruction }

func (instr *IUSHR) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(int32(uint32(val1) >> (val2 & 0x1f)))
}

// LUSHR long 逻辑右移（0x7d）：先转 uint64 再移。
type LUSHR struct{ base.NoOperandsInstruction }

func (instr *LUSHR) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopLong()
	stack.PushLong(int64(uint64(val1) >> (val2 & 0x3f)))
}

// ---- 位运算（0x7e–0x83）----

// IAND int 按位与（0x7e）。
type IAND struct{ base.NoOperandsInstruction }

func (instr *IAND) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 & val2)
}

// LAND long 按位与（0x7f）。
type LAND struct{ base.NoOperandsInstruction }

func (instr *LAND) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopLong()
	val1 := stack.PopLong()
	stack.PushLong(val1 & val2)
}

// IOR int 按位或（0x80）。
type IOR struct{ base.NoOperandsInstruction }

func (instr *IOR) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 | val2)
}

// LOR long 按位或（0x81）。
type LOR struct{ base.NoOperandsInstruction }

func (instr *LOR) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopLong()
	val1 := stack.PopLong()
	stack.PushLong(val1 | val2)
}

// IXOR int 按位异或（0x82）。
type IXOR struct{ base.NoOperandsInstruction }

func (instr *IXOR) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopInt()
	val1 := stack.PopInt()
	stack.PushInt(val1 ^ val2)
}

// LXOR long 按位异或（0x83）。
type LXOR struct{ base.NoOperandsInstruction }

func (instr *LXOR) Execute(frame *rtda.Frame) {
	stack := frame.OperandStack
	val2 := stack.PopLong()
	val1 := stack.PopLong()
	stack.PushLong(val1 ^ val2)
}
