// Object 占位类型（M04 任务 1 附属，对应书第 4 章的过渡做法）。
package rtda

// Object 是运行时对象的占位结构体。
//
// M04 的 LocalVars / OperandStack 只需要「存在一个引用类型可存取」；
// 真正的对象模型（类指针、字段槽布局、数组）在 M06 的 heap 包实现。
// 到时 Slot.Ref 改为 *heap.Object 类型，本占位类型整体删除。
type Object struct{}
