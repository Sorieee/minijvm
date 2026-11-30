// ClassFile 顶层结构（M03 任务 5，对应书 3.8 节）。
package classfile

import "fmt"

// magic 是 class 文件的魔数：0xCAFEBABE。
const magic uint32 = 0xCAFEBABE

// ClassFile 是解析后的 class 文件（对应一个类/接口）。
//
// 字段全部导出：M06 起 heap 层的运行时类模型要直接读这些字段
// （方法表、字段表、常量池），不导出就得在 classfile 包里再包一层
// 访问器，纯属多余。
//
// 命名说明：文档草稿里写的是小写字段（minorVersion 等），这里改成
// 导出形式 MinorVersion 等——Go 惯例是导出字段用大写开头。
type ClassFile struct {
	MinorVersion uint16 // 次版本号（v52 是 0）
	MajorVersion uint16 // 主版本号（Java 8 = 52；本项目只支持 ≤ 52）

	ConstantPool ConstantPool // 常量池（按槽位索引）

	AccessFlags uint16 // 类访问标志（public/final/abstract/interface…）
	ThisClass   uint16 // 指向本类的常量池 Class 索引
	SuperClass  uint16 // 指向父类的常量池 Class 索引（0 = 只有 Object）

	Interfaces []uint16 // 直接实现的接口，常量池 Class 索引列表

	Fields  []MemberInfo // 字段表
	Methods []MemberInfo // 方法表

	Attributes []AttributeInfo // 类级属性（SourceFile / Signature / BootstrapMethods…）
}

// Parse 解析 class 文件字节，返回结构化的 ClassFile。
//
// 完整布局（JVM 规范 §4.1）：
//
//	u4 magic = 0xCAFEBABE
//	u2 minor_version
//	u2 major_version
//	u2 constant_pool_count + 常量池
//	u2 access_flags
//	u2 this_class
//	u2 super_class
//	u2 interfaces_count + interfaces[]
//	u2 fields_count + field_info[]
//	u2 methods_count + method_info[]
//	u2 attributes_count + attribute_info[]
//
// 错误约定：格式非法一律返回包装 ErrClassFormat 的错误（含出错偏移），
// 调用方用 errors.Is(err, ErrClassFormat) 判定。
//
// 版本校验：major_version > 52 时应报错（本项目只支持 Java 8 及更早）。
func Parse(classData []byte) (*ClassFile, error) {
	r := NewClassReader(classData)

	magicValue, err := r.ReadUint32()
	if err != nil {
		return nil, err
	}
	if magicValue != magic {
		return nil, fmt.Errorf("%w: 非法魔数 %08X（偏移 0）", ErrClassFormat, magicValue)
	}
	minorVersion, err := r.ReadUint16()
	if err != nil {
		return nil, err
	}
	majorVersion, err := r.ReadUint16()
	if err != nil {
		return nil, err
	}
	if majorVersion > 52 { // 本项目支持 Java 8 及更早
		return nil, fmt.Errorf("%w: 不支持的 major version %d（偏移 %d）",
			ErrClassFormat, majorVersion, r.Pos()-2)
	}

	constantPool, err := readConstantPool(r)
	if err != nil {
		return nil, err
	}
	// 成员和属性解析要靠 reader 回查常量池索引，必须在读它们之前回填。
	r.cp = constantPool

	accessFlags, err := r.ReadUint16()
	if err != nil {
		return nil, err
	}
	thisClass, err := r.ReadUint16()
	if err != nil {
		return nil, err
	}
	superClass, err := r.ReadUint16()
	if err != nil {
		return nil, err
	}

	interfaceCount, err := r.ReadUint16()
	if err != nil {
		return nil, err
	}
	interfaces := make([]uint16, interfaceCount)
	for i := 0; i < int(interfaceCount); i++ {
		index, err := r.ReadUint16()
		if err != nil {
			return nil, err
		}
		interfaces[i] = index
	}

	fieldCount, err := r.ReadUint16()
	if err != nil {
		return nil, err
	}
	fields := make([]MemberInfo, fieldCount)
	for i := 0; i < int(fieldCount); i++ {
		field, err := readMemberInfo(r)
		if err != nil {
			return nil, err
		}
		fields[i] = field
	}

	methodCount, err := r.ReadUint16()
	if err != nil {
		return nil, err
	}
	methods := make([]MemberInfo, methodCount)
	for i := 0; i < int(methodCount); i++ {
		method, err := readMemberInfo(r)
		if err != nil {
			return nil, err
		}
		methods[i] = method
	}

	attributes, err := readAttributes(r)
	if err != nil {
		return nil, err
	}

	return &ClassFile{
		MinorVersion: minorVersion,
		MajorVersion: majorVersion,
		ConstantPool: constantPool,
		AccessFlags:  accessFlags,
		ThisClass:    thisClass,
		SuperClass:   superClass,
		Interfaces:   interfaces,
		Fields:       fields,
		Methods:      methods,
		Attributes:   attributes,
	}, nil
}

// ClassName 返回本类的内部形式类名（如 "java/lang/Object"）。
//
// 内部形式用斜杠分隔；面向用户的点分形式（java.lang.Object）在
// 打印错误信息时转换。
func (cf *ClassFile) ClassName() string {
	return cf.ConstantPool.GetClassName(cf.ThisClass)
}

// SuperClassName 返回父类的内部形式类名；本类无父类（只有 Object）时
// 返回空串。
func (cf *ClassFile) SuperClassName() string {
	return cf.ConstantPool.GetClassName(cf.SuperClass)
}

// InterfaceNames 返回直接实现的接口的内部形式类名列表。
func (cf *ClassFile) InterfaceNames() []string {
	var names []string
	for _, index := range cf.Interfaces {
		names = append(names, cf.ConstantPool.GetClassName(index))
	}
	return names
}

// String 返回便于调试的一行摘要（类名 + 版本）。
func (cf *ClassFile) String() string {
	return fmt.Sprintf("ClassFile{%s, v%d.%d, methods=%d, fields=%d}",
		cf.ClassName(), cf.MajorVersion, cf.MinorVersion, len(cf.Methods), len(cf.Fields))
}
