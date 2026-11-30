// LocalVars 验收测试（docs/milestones/M04-rtda.md 用例 1–4）。
package rtda

import (
	"math"
	"testing"
)

// 用例 1：int 写读一致。
func TestLocalVarsInt(t *testing.T) {
	lv := NewLocalVars(4)
	for _, v := range []int32{0, -7, math.MaxInt32, math.MinInt32} {
		lv.SetInt(0, v)
		if got := lv.GetInt(0); got != v {
			t.Errorf("SetInt/GetInt(%d) = %d", v, got)
		}
	}
}

// 用例 2：long 双槽写读，且相邻槽不受污染。
func TestLocalVarsLong(t *testing.T) {
	lv := NewLocalVars(8)
	for _, v := range []int64{-1, math.MinInt64, math.MaxInt64, 0x1_80000000, 1 << 40, 1234567890123} {
		lv.SetLong(0, v)
		if got := lv.GetLong(0); got != v {
			t.Errorf("SetLong/GetLong(%#x) = %#x", v, got)
		}
	}
	// 相邻槽不污染：long 占 idx、idx+1，idx+2 的值必须完好。
	lv.SetInt(2, 42)
	lv.SetLong(0, -1) // 两槽全 1
	if got := lv.GetInt(2); got != 42 {
		t.Errorf("相邻槽被 long 污染：GetInt(2) = %d, want 42", got)
	}
}

// 用例 3：double / float / ref 写读（位模式无损）。
func TestLocalVarsDoubleFloatRef(t *testing.T) {
	lv := NewLocalVars(8)
	for _, v := range []float64{-3.14159, math.MaxFloat64, math.SmallestNonzeroFloat64, -0.0, 0} {
		lv.SetDouble(0, v)
		if got := lv.GetDouble(0); got != v {
			t.Errorf("SetDouble/GetDouble(%v) = %v", v, got)
		}
	}
	for _, v := range []float32{-3.14, math.MaxFloat32} {
		lv.SetFloat(0, v)
		if got := lv.GetFloat(0); got != v {
			t.Errorf("SetFloat/GetFloat(%v) = %v", v, got)
		}
	}
	obj := &Object{}
	lv.SetRef(3, obj)
	if lv.GetRef(3) != obj {
		t.Error("SetRef/GetRef 引用不一致")
	}
	if lv.GetRef(4) != nil {
		t.Error("未写入的 ref 槽应为 nil（aconst_null 语义）")
	}
}

// 用例 4：越界索引必须 panic（项目约定的错误风格：切片天然越界）。
func TestLocalVarsIndexOutOfBoundsPanics(t *testing.T) {
	lv := NewLocalVars(4)
	defer func() {
		if recover() == nil {
			t.Fatal("越界 SetInt 应 panic（index out of range）")
		}
	}()
	lv.SetInt(10, 1) // 容量 4，索引 10
}
