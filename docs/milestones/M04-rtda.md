# M04 运行时数据区

## 目标

实现线程私有的运行时数据结构：槽、局部变量表、操作数栈、帧、栈、线程。堆（heap 包）尚未出现，用占位对象。

## 对应书章节

第 4 章「运行时数据区」。

## 前置依赖

M03（能解析出 Code 属性的 maxStack/maxLocals）。

## JVM 规范依据（JVMS SE 8）

- **§2.5 Run-Time Data Areas**：定义六类运行时数据区。本项目 M04 只实现线程私有的两类——pc 寄存器与 JVM 栈；堆、方法区、运行时常量池是线程共享区，M06+ 由 heap 包实现；本地方法栈不模拟（native 调用直接走 Go 栈，M11）。
- **§2.5.1 pc Register**：每线程一个；执行非 native 方法时保存当前指令的地址。对应 `Thread.pc`。
- **§2.5.2 Java Virtual Machine Stacks**：每线程一个私有栈，帧 LIFO 入出。两种异常：栈深超过允许 → `StackOverflowError`（对应 `-Xss` 限深）；扩展失败 → `OutOfMemoryError`（本项目不模拟 OOM）。
- **§2.6 Frames**：每次方法调用新建一帧入栈，方法完成（正常/异常）时出栈。帧含局部变量表、操作数栈，以及动态链接/返回地址信息（M09 异常、M11 native 才用到，M04 只留结构位）。
- **§2.6.1 / §2.6.2 槽位规则**：一个槽容纳 int/float/reference；**long/double 占两个连续槽**，第二个槽不可单独读写。局部变量表与操作数栈同规则。
- **容量编译期确定**：局部变量表大小与操作数栈深度编译期定死，存放在 Code 属性的 `max_locals` / `max_stack`（§4.7.3）——这是 M04 用 `classfile.CodeAttribute` 分配两者的规范依据。
- **§2.6.4/2.6.5 方法完成**：正常完成把返回值压回调用者操作数栈、当前帧出栈；异常完成沿帧链向上传播（M09 实装）。M04 的 `Clear()` / `PopFrame` 为这两条路径做数据结构准备。

## 结构图

### 运行时数据区总览

```
JVM 运行时数据区（JVMS §2.5）
┌──────────────── 线程共享（M06+ heap 包）────────────────┐
│  Heap（对象/数组实例）                                   │
│  Method Area（类结构、运行时常量池）                       │
└─────────────────────────────────────────────────────────┘
┌──────────────── 线程私有（M04 rtda 包）─────────────────┐   ┌─────────────┐
│ Thread                                                  │   │ 其他线程 …   │
│  ├─ pc（§2.5.1 程序计数器）                               │   └─────────────┘
│  └─ JvmStack（§2.5.2，-Xss 限深）                        │
│      └─ Frame × N（§2.6）                                │
└─────────────────────────────────────────────────────────┘
（Native Method Stacks 不模拟：native 调用直接走 Go 栈，M11）
```

### 调用链与帧链表（main → compute → helper）

```
Thread
 ├─ pc ──────► 当前指令地址（跳转指令改写栈顶帧的 NextPC，M05）
 └─ JvmStack（maxSize = -Xss 折算的帧数上限，M04 近似计量）
     top ──► Frame(helper)  ◄─ 栈顶 = CurrentFrame
              │ lower
              ▼
             Frame(compute)
              │ lower
              ▼
             Frame(main)    ◄─ 栈底，lower = nil

PopFrame 弹栈顶并把 top 移到 lower；PopFrame 空栈返回 nil
（解释器以「栈空」作为程序正常结束条件，不 panic）
```

### 单个栈帧内部

```
Frame（一次方法调用，容量全部来自 Code 属性）
 ├─ lower        *Frame      链表：指向下层帧
 ├─ Thread       *Thread     所属线程
 ├─ NextPC       int         下一条指令地址（跳转指令改写，M05 消费）
 ├─ LocalVars    ▼           容量 = Code.maxLocals（§4.7.3）
 └─ OperandStack ▼           深度 = Code.maxStack
```

### 槽语义（long/double 双槽是全包正确性地基）

```
int / float / ref（单槽）          long / double（两槽，第二槽留空）
┌──────────────────┐              ┌────────────┬────────────┐
│ Num=int32 位模式   │              │ 低 32 位    │ 高 32 位    │
│ 或 Ref 指针       │              │ (槽 idx)   │ (槽 idx+1) │
└──────────────────┘              └────────────┴────────────┘

LocalVars.SetLong(idx, v)：低 32 位进槽 idx，高 32 位进槽 idx+1
OperandStack：PushLong 后 size += 2；PopLong 一次弹两格

LIFO 与双槽的交互（验收用例 6）：
  PushLong(a) → PushInt(b)   栈（size 增大方向 →）: [a][a'][b]
  PopInt()  = b   ← 单槽先出
  PopLong() = a   ← 再一次弹两格
```

## 任务清单

### 1. 槽 — `internal/rtda/slot.go`

```go
type Slot struct {
    Num int32
    Ref *Object // M04 阶段为 rtda 包内占位 type Object struct{}；
                  // M06 引入 heap 包后重构为 *heap.Object（见 DESIGN.md §3）
}
```

### 2. 局部变量表 — `internal/rtda/local_vars.go`

按 `maxLocals` 分配的 `[]Slot`，方法族：

```
SetInt/GetInt(idx)          SetLong/GetLong(idx)      // long 占 idx、idx+1 两槽
SetFloat/GetFloat(idx)      SetDouble/GetDouble(idx)
SetRef/GetRef(idx)
```

越界访问必须报错（不静默）。

### 3. 操作数栈 — `internal/rtda/operand_stack.go`

按 `maxStack` 分配 `[]Slot` + `size` 指针：

```
PushInt/PopInt ... PushLong/PopLong（占两槽）... PushRef/PopRef
PushSlot/PopSlot（M06 用于传参复制）
Clear()（调用返回时复用帧）
```

### 4. 栈帧 — `internal/rtda/frame.go`

```go
type Frame struct {
    lower        *Frame   // 链表
    LocalVars    *LocalVars
    OperandStack *OperandStack
    Thread       *Thread
    NextPC       int
    // M06 加 Method *heap.Method
}
```

### 5. JVM 栈 — `internal/rtda/jvm_stack.go`

链式 push/pop；构造时传 maxSize（来自 `-Xss`），超过限制 `panic("java.lang.StackOverflowError")`（M09 改为抛真异常对象）。 pop 空栈返回 nil（解释器以栈空为结束条件）。

### 6. 线程 — `internal/rtda/thread.go`

```go
type Thread struct {
    pc    int
    stack *JvmStack
}
func NewThread(xss int) *Thread
func (self *Thread) PC() int / SetPC(int)
func (self *Thread) PushFrame / PopFrame / CurrentFrame / TopFrame
```

## 关键难点

- **long/double 双槽**：PushLong 时 `size += 2`，第二槽留空；PopLong 读两槽。Get/Set 局部变量同理。这是后续所有算术指令正确性的地基，必须用单测钉死
- 栈帧链表方向（lower 指向下层帧）与 pop 空判定
- `-Xss` 帧数上限：M04 用「帧数」近似（书的做法），不做字节级计量

## 验收标准（TDD 先行）

`internal/rtda/*_test.go`：

| # | 用例 | 期望 |
|---|------|------|
| 1 | LocalVars int 写读 | 值一致 |
| 2 | LocalVars long 双槽写读，且相邻槽不受污染 | 值一致 |
| 3 | LocalVars double/ref 写读 | 值一致 |
| 4 | 越界索引 | 返回错误/panic（定一种，一致贯彻） |
| 5 | OperandStack 100 个 int 进出 | LIFO 顺序正确 |
| 6 | PushLong 后 PushInt | PopInt 先出、PopLong 后出且值正确 |
| 7 | JvmStack 超过 maxSize push | panic StackOverflowError 文案 |
| 8 | Thread 帧链 push/pop/current | 链序正确 |
| 9 | rtda 包覆盖率 | ≥ 80% |

## 完成动作

- commit：`feat: 运行时数据区（槽/局部变量表/操作数栈/帧/线程）`
- tag：`m04`
- 更新 README 进度表
