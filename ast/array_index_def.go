//
// The RXScript author
// ArrayIndexDef represent list[x] object

package ast

import "fmt"

var _ Node = (*ArrayIndexDef)(nil)

// ArrayIndexDef array value index operator
// Value can be any value, even ArrayIndexDef
// Index is the index number
// such as: v = [1,2,3][1]
// Value is [1,2,3]
// Index is 1
// or, v = [[1, 2],[2, 3]][1][1]
// Value is [[1, 2],[2, 3]][1]
// Index is 1
type ArrayIndexDef struct {
	Value Node
	Index Node
}

func (x *ArrayIndexDef) Any(handler RxeHandler) any {
	nodes := x.Value.Any(handler).([]Node)
	index := rawValue(x.Index.Any(handler), handler)
	if _, ok := index.(int64); !ok {
		return ThrowSystemError("RXScript: index must be an integer")
	}
	iv := index.(int64)
	if iv >= int64(len(nodes)) {
		return ThrowSystemErrorWithFormat("RXScript: index out of range, index: %d, total: %d", iv, len(nodes))
	}
	return nodes[iv].Any(handler)
}

func (x *ArrayIndexDef) String() string {
	return fmt.Sprintf(`'%s[%d]'`, x.Value.String(), x.Index)
}

// Type ast.ArrayIndexDefAstCmd
func (x *ArrayIndexDef) Type() CmdType {
	return ArrayIndexDefAstCmd
}

// Execute the ArrayIndexDef and return the value of the value
// return value must be ast.AstNode
// user should use `CheckSystemError` to check value or system error occurred.
func (x *ArrayIndexDef) Execute(e RxeHandler) any {
	v := x.Value.Execute(e)
	index := rawValue(x.Index.Any(e), e)
	if _, ok := index.(int64); !ok {
		return ThrowSystemError("RXScript: index must be an integer")
	}
	iv := index.(int64)
	switch vv := v.(type) {
	case *StringDef:
		if iv >= int64(len(vv.Value)) {
			return ThrowSystemErrorWithFormat("RXScript: index out of range, index: %d, total: %d", iv, len(vv.Value))
		}
		return &StringDef{Value: string(vv.Value[iv])}
	case *ArrayDef:
		v := vv.Execute(e)
		if v == nil {
			return ThrowSystemError("RXScript: null value can't be indexed")
		}
		if iv >= int64(len(v.(*ArrayDef).Value)) {
			return ThrowSystemErrorWithFormat("RXScript: index out of range, index: %d, total: %d", iv, len(v.([]Node)))
		}
		return v.(*ArrayDef).Value[iv]
	default:
		return ThrowSystemErrorWithFormat("RXScript: value of '%v' can't be indexed", rawValue(vv, e))
	}
}
