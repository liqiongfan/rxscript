//
// The RXScript author
// PlusDoubleDef represent ++

package ast

import (
	"fmt"
	"math/big"
)

var _ Node = (*PlusDoubleDef)(nil)

type PlusDoubleDef struct {
	A Node
}

func (p *PlusDoubleDef) Any(handler RxeHandler) any {
	return CheckSystemError(p.Execute(handler), handler).(Node).Any(handler)
}

func (p *PlusDoubleDef) String() string {
	return "'++'"
}

func (p *PlusDoubleDef) Execute(e RxeHandler) any {
	var ret, ov Node
	x := rawValue(p.A, e)

	switch n := x.(type) {
	case int64:
		ov = &IntDef{Value: n}
		ret = &IntDef{Value: n + 1}
	case float64:
		ov = &DoubleDef{Value: n}
		ret = &DoubleDef{Value: n + 1}
	case string:
		na, ok := new(big.Rat).SetString(n)
		if !ok {
			return ThrowSystemErrorWithFormat("RXScript: cannot apply operator '++' to types '%T'", x)
		}
		r := new(big.Rat).Add(na, new(big.Rat).SetInt64(1))
		ret = &StringDef{Value: StripTrailingZeros(r.FloatString(FloatPrecisionWidth))}
		ov = &StringDef{Value: n}
	default:
		return ThrowSystemErrorWithFormat("RXScript: cannot apply operator '++' to types '%T'", x)
	}

	switch stmt := p.A.(type) {
	case *GetAttributeDef:
		obj := CheckSystemError(stmt.Object.Execute(e), e)
		attr := CheckSystemError(rawValue(stmt.Attribute.Execute(e), e), e)
		attrName := fmt.Sprintf(`%v`, attr)
		switch obj := obj.(type) {
		case *Class:
			obj.variables[attrName] = ret
			return ov
		case *DictionaryDef:
			obj.Values[attrName] = ret
			return ov
		case *ArrayIndexDef:
			v := obj.Value.Execute(e)
			index := rawValue(obj.Index.Any(e), e)
			if _, ok := index.(int64); !ok {
				return ThrowSystemError("RXScript: index must be an integer")
			}
			iv := index.(int64)
			switch vv := v.(type) {
			case *ArrayDef:
				v := vv.Execute(e)
				if v == nil {
					return ThrowSystemError("RXScript: null value can't be indexed")
				}
				if iv >= int64(len(v.(*ArrayDef).Value)) {
					return ThrowSystemErrorWithFormat("RXScript: index out of range, index: %d, total: %d", iv, len(v.([]Node)))
				}
				v.(*ArrayDef).Value[iv] = ret
				return ov
			default:
				return ThrowSystemErrorWithFormat("RXScript: value of '%v' can't be indexed", rawValue(vv, e))
			}
		default:
			return ThrowSystemErrorWithFormat("RXScript: cannot found object with name: '%s'", stmt.Object)
		}
	case *VariableDef:
		e.SetArgs(stmt.Name, ret)
		return ov
	default:
		name := rawValue(p.A, e)
		e.SetArgs(name.(string), ret)
		return ov
	}
}

func (p *PlusDoubleDef) Type() CmdType {
	return PlusDoubleDefAstCmd
}
