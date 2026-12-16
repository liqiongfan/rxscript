//
// The RXScript author
// ClassDef represent a dictionary or array-index in RXScript, very similar to Go's map

package ast

var _ Node = (*DictionaryIndexDef)(nil)

type DictionaryIndexDef struct {
	Values Node
	Key    Node
}

func (x *DictionaryIndexDef) Any(e RxeHandler) any {
	values := x.Values.Any(e)
	switch value := values.(type) {
	case *DictionaryDef:
		key := x.Key.Any(e)
		switch k := key.(type) {
		case *StringDef:
			return value.Values[k.Value]
		}
	case *ArrayDef, *StringDef:
		nodes := x.Values.Any(e).([]Node)
		index := rawValue(x.Key.Any(e), e)
		if _, ok := index.(int64); !ok {
			return ThrowSystemError("RXScript: index must be an integer")
		}
		iv := index.(int64)
		if iv >= int64(len(nodes)) {
			return ThrowSystemErrorWithFormat("RXScript: index out of range, index: %d, total: %d", iv, len(nodes))
		}
		return nodes[iv].Any(e)
	}
	return nil
}

func (x *DictionaryIndexDef) Type() CmdType {
	return DictionaryIndexDefAstCmd
}

func (x *DictionaryIndexDef) Execute(e RxeHandler) any {
	values := x.Values.Execute(e)
	switch value := values.(type) {
	case *DictionaryDef:
		key := x.Key.Execute(e)
		switch k := key.(type) {
		case *StringDef:
			return value.Values[k.Value]
		}
	case *StringDef:
		index := rawValue(x.Key.Any(e), e)
		if _, ok := index.(int64); !ok {
			return ThrowSystemError("RXScript: index must be an integer")
		}
		iv := index.(int64)
		if iv >= int64(len(value.Value)) {
			return ThrowSystemErrorWithFormat("RXScript: index out of range, index: %d, total: %d", iv, len(value.Value))
		}
		return &StringDef{Value: string(value.Value[iv])}
	case *ArrayDef:
		index := rawValue(x.Key.Any(e), e)
		if _, ok := index.(int64); !ok {
			return ThrowSystemError("RXScript: index must be an integer")
		}
		iv := index.(int64)
		v := value.Execute(e)
		if v == nil {
			return ThrowSystemError("RXScript: null value can't be indexed")
		}
		if iv >= int64(len(v.(*ArrayDef).Value)) {
			return ThrowSystemErrorWithFormat("RXScript: index out of range, index: %d, total: %d", iv, len(v.([]Node)))
		}
		return v.(*ArrayDef).Value[iv]
	}
	return ThrowSystemErrorWithFormat("RXScript: dict[key] need dictionary, not dict[%s]", x.Key.String())
}

func (x *DictionaryIndexDef) String() string {
	return "dict[" + x.Key.String() + "]"
}
