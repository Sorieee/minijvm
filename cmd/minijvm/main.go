// minijvm 命令行入口。
//
// 当前状态：M04——类路径三段查找 + class 文件解析已接通，运行时数据区
// 就绪；M05 起解释器执行字节码（临时出口 -Xtest <class>，M14 退役；
// 真 main 执行与 System.out 桥接在 M06/M11）。里程碑推进路线见 docs/PLAN.md。
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"minijvm/internal"
	"minijvm/internal/classfile"
	"minijvm/internal/classpath"
	"minijvm/internal/logging"
)

func main() {
	cmd := internal.ParseCmd()

	// 日志初始化：-verbose:class 时类加载追踪走 logging.Debug，
	// 级别至少提升到 debug；初始化失败属致命错误（fail fast），直接退出。
	level := cmd.LogLevel
	if cmd.VerboseClassFlag && level == internal.DefaultLogLevel {
		level = "debug"
	}
	if err := logging.Setup(level); err != nil {
		fmt.Fprintf(os.Stderr, "minijvm: %v\n", err)
		os.Exit(1)
	}

	if cmd.VersionFlag {
		fmt.Printf("minijvm version %s\n", internal.VERSION)
		return
	}
	if cmd.HelpFlag || cmd.Class == "" {
		cmd.PrintUsage()
		if cmd.Class == "" {
			os.Exit(1)
		}
		return
	}

	logging.Debug("starting minijvm",
		"version", internal.VERSION,
		"classpath", cmd.CpOption,
		"xjre", cmd.XjreOption,
		"xss", cmd.XssOption,
		"class", cmd.Class,
	)
	logging.Debug("program args", "args", fmt.Sprintf("%v", cmd.Args))

	// TODO(M05): 拿到字节后交给解释器执行主类 main 方法。
	if err := locateMainClass(cmd); err != nil {
		fmt.Fprintf(os.Stderr, "minijvm: %v\n", err)
		os.Exit(1)
	}
}

// locateMainClass 按 boot → ext → user 定位主类字节，找到后打印
// 「Found class: <名> => <命中 Entry> (<n> bytes)」（M02 验收输出）。
//
// 错误处理：类未找到转成带原始类名的友好错误（用户写的是 demo.Hello，
// 内部查找用的是 demo/Hello）；其余错误（jre 缺失、jar 损坏等）原样上抛。
func locateMainClass(cmd *internal.Cmd) error {
	// 错误信息统一由本函数 / main 打印一次：ParseTo 的错误已经随返回值上抛，
	// 这里传 io.Discard 避免同一错误打印两遍。
	cp, err := classpath.ParseTo(cmd.XjreOption, cmd.CpOption, io.Discard)
	if err != nil {
		return err
	}

	data, hit, err := cp.ReadClass(toInternalClassName(cmd.Class))
	if err != nil {
		if errors.Is(err, classpath.ErrClassNotFound) {
			return fmt.Errorf("class not found: %s（-cp=%q）", cmd.Class, cmd.CpOption)
		}
		return err
	}

	cf, err := classfile.Parse(data)
	if err != nil {
		if errors.Is(err, classfile.ErrClassFormat) {
			return fmt.Errorf("invalid class file %s: %w", cmd.Class, err)
		}
		return err
	}

	// TODO(M05): 临时调试出口 -Xtest <class>（本里程碑新增，M14 退役）：
	//   1. 加载 class（复用 classpath + classfile.Parse），找 public static int test()
	//   2. 按 Code 属性的 maxLocals/maxStack 建 Thread/Frame
	//   3. instructions.Loop(thread, frame, code) 解释执行
	//   4. 打印返回的 int；解释器 panic（未实现 opcode / 除零）在这里
	//      recover 转成用户可读输出
	// 命中主类后的既有行为保留（M03 验收输出）。
	fmt.Printf("Found class: %s => %s (%d bytes)\n", cmd.Class, hit.String(), len(data))
	if logging.IsDebug() {
		logging.Debug(fmt.Sprintf("Parsed: %s (super=%s, methods=%d)",
			cf.ClassName(), cf.SuperClassName(), len(cf.Methods)))
	}
	return nil
}

// toInternalClassName 把主类名从点分（demo.Hello）转成内部斜杠形式（demo/Hello）。
func toInternalClassName(class string) string {
	return strings.ReplaceAll(class, ".", "/")
}
