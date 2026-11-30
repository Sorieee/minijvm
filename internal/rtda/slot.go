// Slot 槽（M04 任务 1，对应书 4.1 节）。
package rtda

// Slot 是局部变量表和操作数栈的最小存储单元。
//
// JVM 规范（§2.6）规定：每个槽能容纳一个 int / float / reference；
// long / double 占两个相邻槽（第一个槽存数值，第二个槽留空不读）。
//
// 数值统一按 int32 存：long 拆高低两个 int32；float 经
// math.Float32bits 位模式转存；double 同理占两槽。类型语义由
// LocalVars / OperandStack 的 Set/Get 方法族负责，槽本身无类型。
//
// Ref 在 M04 是包内占位 *Object；M06 引入 heap 包后改为 *heap.Object，
// 且整个 Slot 类型会挪进 heap 包（Object.fields []Slot 需要它），
// 避免 rtda↔heap 循环 import（见 docs/DESIGN.md §3）。
type Slot struct {
	Num int32
	Ref *Object
}
