// Package rtda 实现线程私有的运行时数据区（JVM 规范 §2.5/§2.6，书第 4 章）。
//
// 结构（与书 ch4 布局一一对应）：
//
//	slot.go            Slot 槽（数值 + 引用；long/double 占两槽）
//	object.go          Object 占位类型（M06 换成 heap.Object 后删除）
//	local_vars.go      LocalVars 局部变量表（按 maxLocals 分配）
//	operand_stack.go   OperandStack 操作数栈（按 maxStack 分配）
//	frame.go           Frame 栈帧（链表节点，持有下一 PC）
//	jvm_stack.go       JvmStack JVM 栈（-Xss 限深，链式 push/pop）
//	thread.go          Thread 线程（pc + JVM 栈）
//
// 两条贯穿全包的约定：
//
//  1. **long/double 占两槽**：写入拆成高/低两个 int32，第二槽只占位不读；
//     读取拼回 64 位。这是后续所有算术/加载指令正确性的地基，M04 用
//     单测钉死（docs/milestones/M04-rtda.md 用例 2/6）。
//  2. **错误风格**：索引越界、栈溢出都属于「内部不变量被破坏」——字节码
//     已通过校验的前提下不该发生。统一用 panic（切片天然 index out of
//     range；栈溢出 panic("java.lang.StackOverflowError")，M09 改为抛
//     真异常对象），不用 error 返回，指令集热路径不背错误分支。
//
// 依赖方向：rtda → heap（单向，见 docs/DESIGN.md §3）。M04 阶段 heap
// 包尚未出现：Slot 与占位 Object 都在本包内；M06 引入 heap 后把 Slot
// 挪到 heap（Object.fields []Slot）、Ref 改指 *heap.Object，避免
// rtda↔heap 循环 import。Frame 的 Thread 字段同理由 M05 执行引擎消费。
package rtda
