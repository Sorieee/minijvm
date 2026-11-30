// Package instructions 实现字节码指令集与解释器（JVMS §6，书第 5 章）。
//
// 结构（M05 落地的部分）：
//
//	base/                 BytecodeReader + Instruction 接口 + 4 个嵌入结构
//	constants/            常量压栈（nop/aconst_null/iconst 系/bipush/sipush）
//	loads/                局部变量表 → 操作数栈（iload 系 + _0.._3）
//	stores/               操作数栈 → 局部变量表（istore 系 + _0.._3）
//	stack/                操作数栈操纵横（pop/dup 族/swap，按槽语义）
//	math/                 算术/移位/位运算（环绕、除零文案、移位掩码）
//	conversions/          类型转换（窄化截断；浮点→整数的饱和/NaN 语义）
//	comparisons/          数值比较 + if 分支（fcmpl/fcmpg 的 NaN 区分）
//	control/              goto / tableswitch / lookupswitch（4 字节对齐）
//	returns/              返回指令（M05 单方法语义：弹帧，值留栈顶）
//	factory.go            NewInstruction 巨型 switch + UnimplementedInstruction
//	interpreter.go        Loop：fetch-decode-execute 循环
//
// M06 起扩展：references/（new/putfield/invoke 系列）、extended/、
// reserved/（invokedynamic 不实现，见 docs/DESIGN.md）。
//
// 三条贯穿全包的约定：
//
//  1. **FetchOperands / Execute 分离**：解释器统一取操作数并把 NextPC
//     推进到下一指令后才 Execute；分支指令在 Execute 里覆盖 NextPC，
//     基准永远是 thread.PC()（本轮指令地址，JVMS §6.5 goto）。
//  2. **操作数结构用嵌入复用**：无操作数/1 字节索引/2 字节索引/分支
//     偏移四类（base 包），指令结构体嵌入对应基类即得 FetchOperands。
//  3. **错误用 panic + 明确文案**：未实现 opcode 必须中断报助记符
//     （禁止静默跳过）；整数除零报 "java.lang.ArithmeticException:
//     / by zero"（M09 换真异常对象）；cmd 层负责 recover 转用户输出。
//
// 依赖方向：instructions → rtda → heap（单向，见 docs/DESIGN.md §3）。
package instructions
