# M05 指令集和解释器

## 目标

建立指令抽象与解释器循环，实现第一批指令（约 90 条：常量/加载/存储/栈操作/算术/转换/比较分支/跳转），能解释执行**纯计算**程序。

## 对应书章节

第 5 章「指令集和解释器」。

## 前置依赖

M03（Code 属性）、M04（帧结构）。

## JVM 规范依据（JVMS SE 8）

- **§6.2 字节码集总表**：全部 202 条指令的「助记符 ↔ opcode ↔ 格式」对照，`factory.go` 的巨型 switch 以它为准（每条 case 注明助记符）。
- **§6.5 指令明细**：每条指令的操作数格式、执行语义、异常。本里程碑全部指令逐条对照它实现（如 `idiv`：整除向零截断、除零抛 `ArithmeticException`；`ishr`：移位数取低 5 位（`& 0x1f`，long 低 6 位））。
- **§2.3/§2.4 数值语义**：int 按 32 位环绕、long 按 64 位环绕（Go 的 `/`、`+` 天然一致）；浮点 NaN 参与比较时的 `fcmpl/fcmpg`（-1/+1 区分）语义在 §6.5。
- **分支偏移基准**：§6.5 `goto`/`if*`——offset 是**相对当前指令自己的地址**（不是下一条），执行时 `pc + offset` 写入 PC。
- **switch 对齐**：§6.5 `tableswitch`/`lookupswitch`——opcode 之后有 0–3 字节 padding，使 default 操作数起始于「相对方法 code 数组起始的 4 字节对齐位置」；default/low/high/跳转表全部按此基准读。
- **Code 属性**（§4.7.3）：`max_stack`/`max_locals` 已在 M04 用于分配帧；M05 解释器还需要它的 `code []byte` 作为取指来源。

## 结构图

### 解释器循环（fetch-decode-execute）

```
Loop(thread, firstFrame, code):
  thread.PushFrame(firstFrame)
  ┌─────────────────────── 每轮 ───────────────────────┐
  │ frame = thread.CurrentFrame()                      │
  │ pc = frame.NextPC;  thread.SetPC(pc)               │ ← 本轮指令地址
  │ opcode = code[pc]                                  │ ← fetch
  │ inst = NewInstruction(opcode)  // 未实现 → 中断报助记符│ ← decode
  │ reader 定位 pc+1;  inst.FetchOperands(reader)       │ ← 取操作数
  │ frame.NextPC = reader.PC                           │ ← 默认顺序推进
  │ inst.Execute(frame)  // 分支指令覆盖 NextPC；        │ ← execute
  │ //                 // ireturn 弹帧                  │
  └────────────────────────────────────────────────────┘
  退出：thread 栈空 → 返回返回值（M05 从 firstFrame 栈顶取）
```

### 指令类别分包与 opcode 版图（M05 范围）

```
instructions/
 ├─ base/            reader + Instruction 接口 + 4 个嵌入结构（操作数复用）
 ├─ constants/  0x00–0x10  nop / aconst_null / iconst·lconst·fconst·dconst 系列 / bipush / sipush
 ├─ loads/      0x15–0x2d  iload·lload·fload·dload·aload + 各自 _0.._3
 ├─ stores/     0x36–0x4e  istore·lstore·fstore·dstore·astore + 各自 _0.._3
 ├─ stack/      0x57–0x5f  pop·pop2·dup 族·swap
 ├─ math/       0x60–0x83  i/l/f/d × add·sub·mul·div·rem·neg + 移位 + 位运算
 ├─ conversions 0x85–0x93  i2·/l2·/f2·/d2· 系列 + i2b/i2c/i2s
 ├─ comparisons 0x94–0xa4  lcmp·fcmpl·fcmpg·dcmpl·dcmpg + if_icmp* ×6 + if* ×6
 ├─ control/    0xa7/0xaa/0xab  goto / tableswitch / lookupswitch
 ├─ returns/    0xac–0xb1  ireturn·lreturn·freturn·dreturn·areturn·return
 ├─ extended/   0x84  iinc（javadoc 把 i++/i+=n 编译成它，循环必备；
 │                     wide 0xc4 M06 随 references 补）
 └─   （returns 不在书 ch5 表里，但验收用例 1 的 ireturn 需要；M06 起
     invoke 系列在 references 包补，此处只做「弹帧」语义）
```

### tableswitch 内存布局（4 字节对齐是本里程碑最易错点）

```
code 数组（方法起点为对齐基准 0）：
      ┌────────┬────────┬──────────────────────┬──────────────┐
      │ opcode │padding │ default │low │high │…match 表…│
      │  0xaa  │0..3 字节│   u4    │ u4 │ u4  │(high-low+1)×u4│
      └────────┴────────┴──────────────────────┴──────────────┘
               ▲
               └─ 向上对齐到 (pc+1) 之后的第一个 4 的倍数
                  （基准是方法的 code 起始，不是相对 pc）

所有 u4 偏移都是相对「tableswitch 指令自己的地址」：
  匹配 idx → NextPC = 指令地址 + offsets[idx - low]
  未匹配   → NextPC = 指令地址 + default
```

### NextPC 管理时序（双写语义）

```
解释器：frame.NextPC = reader.PC      （顺序推进，先写）
分支指令：frame.NextPC = 指令地址 + offset（后写，覆盖）
→ Execute 里读取基准永远是 thread.PC()（本轮指令地址），不是 NextPC
```

## 任务清单

### 1. 指令抽象 — `internal/instructions/base/`

```go
type BytecodeReader struct { Code []byte; PC int }
// ReadInt8/Uint8/Int16/Uint16/Int32/Int32s(n)/Int64

type Instruction interface {
    FetchOperands(reader *base.BytecodeReader)
    Execute(frame *rtda.Frame)
}

type NoOperandsInstruction struct{}       // 大多数指令无操作数
type Index8Instruction struct{ Index uint } // 1 字节索引（局部变量表）
type Index16Instruction struct{ Index uint } // 2 字节索引（ldc_w 等）
type BranchInstruction struct{ Offset int } // 分支：NextPC = 当前指令 PC + Offset
// 各自提供 FetchOperands 默认实现 + 嵌入复用
```

`Execute` 修改帧：`frame.NextPC = ...`（分支指令）或操作栈/局部变量表。

### 2. 指令类别子包（每包一文件族，每个类别一个文件或几个文件）

| 包 | 指令（M05 范围） |
|----|------------------|
| `constants` | nop(0x00)、aconst_null、iconst_m1..iconst_5、lconst_0/1、fconst_0/1/2、dconst_0/1、bipush、sipush |
| `loads` | iload(0x15)…aload(0x19) + `_<n>` 短格式全系列（iload_0..3、lload_0..3、fload、dload、aload 各 0..3） |
| `stores` | istore(0x36)…astore(0x4a) + `_0.._3` 短格式全系列 |
| `stack` | pop/pop2、dup/dup_x1/dup_x2/dup2/dup2_x1/dup2_x2、swap |
| `math` | i/l/f/d × add/sub/mul/div/rem/neg + 移位（shl/shr/ushr）+ 位运算（and/or/xor） |
| `conversions` | i2b/i2c/i2s/i2l/i2f/i2d、l2i/l2f/l2d、f2i/f2l/f2d、d2i/d2l/d2f |
| `comparisons` | lcmp、fcmpl/fcmpg、dcmpl/dcmpg、if_icmp<eq,ne,lt,le,gt,ge>、if<eq,ne,lt,le,gt,ge>（含引用判等 if_acmpeq/acmpne 在 references 补） |
| `control` | goto、tableswitch、lookupswitch（4 字节对齐 padding！） |

### 3. opcode 查表工厂 — `internal/instructions/factory.go`

```go
func NewInstruction(opcode byte) Instruction // 巨型 switch，每条指令注明助记符注释
```

未实现 opcode：返回带助记符的 `UnimplementedError`，解释器中断并输出「opcode 0x?? (mnemonic) not implemented」——**禁止静默跳过**。

### 4. 解释器循环 — `internal/instructions/interpreter.go`

```
Loop(thread, firstFrame):
  for thread 栈非空:
    frame = thread.CurrentFrame
    pc = frame.NextPC; thread.pc = pc
    code = frame 方法字节码
    inst = NewInstruction(code[pc]); reader 定位 pc+1
    inst.FetchOperands(reader); frame.NextPC = reader.PC
    inst.Execute(frame)
    // M05 阶段：ireturn 等返回指令把栈弹空 → 结束
```

除零（idiv/rem）M05 先返回明确错误（`ArithmeticException` 文案），M09 换真异常对象。

### 5. 临时调试入口 `-Xtest <class>`（本里程碑新增，M14 退役）

- 加载 class（复用 M02 classpath + M03 解析），找 `static int test()` 方法
- 建 Thread/Frame，解释执行，**打印返回的 int**
- 这是 M05–M07 阶段唯一的端到端可见出口（真 println 桥接在 M06，全链路在 M11）

### 6. math 细节规范

- int 运算按 int32 环绕、long 按 int64；除法向零截断（Go `/` 天然一致）
- `ishr/iushr`：无符号右移需 `uint32` 位移掩码 `& 0x1f`（long `& 0x3f`）
- 浮点 `NaN` 比较：fcmpl/fcmpg 的 -1/+1 区分必须实现

## 关键难点

- **tableswitch/lookupswitch 的 4 字节对齐**：操作数从 `(pc+1)` 向上对齐到 4 的倍数处开始读，default/low/high/匹配表都要按此偏移计算
- NextPC 管理：所有指令执行前 reader 已把 NextPC 推到下一指令，分支指令再覆盖
- dup_x1 等「插入式」复制指令容易写反，逐一配单测

## 验收标准（TDD 先行）

1. 单测：手工构造 code 字节 + Frame，跑 Loop 后断言栈/局部变量
2. Java 侧：`tests/java/arith/`（Sum1to100、FibRecursion、ArithMix、SwitchTest），每个类含 `public static int test()`

| # | 用例 | 期望 |
|---|------|------|
| 1 | 手写字节 `iconst_1 iconst_2 iadd ireturn` | 返回 3 |
| 2 | long 加法/位移（lconst 系 + lushr） | 值正确（含负数） |
| 3 | `-Xtest Sum1to100` | 5050 |
| 4 | `-Xtest FibRecursion`（n=20） | 6765 |
| 5 | `-Xtest SwitchTest` | 两分支 switch（table/lookup）都正确 |
| 6 | 除零 | 报 ArithmeticException 文案，非 panic |
| 7 | 遇到未实现 opcode | 中断并打印助记符 |
| 8 | instructions 核心包覆盖率 | ≥ 80% |

## 完成动作

- commit：`feat: 指令集与解释器（常量/加载/存储/栈/算术/转换/比较/控制）`
- tag：`m05`
- 更新 README 进度表
