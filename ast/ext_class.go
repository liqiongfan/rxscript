//
// The RXScript author
// ExtClass represent ExtClass object instance

package ast

var _ Node = (*ExtClass)(nil)

type ExtClass struct {
	// ExtClass name
	Name string

	// Author
	Author string

	// Author email
	Email string

	// ExtClass variables
	variables map[string]Node

	// functions
	functions map[string]interface {
		WithArgs(nd any, e RxeHandler, args ...any)
		Inject(obj *ExtClass)
		Execute(RxeHandler) any
	}
}

func (x *ExtClass) Dump() *ExtClass {
	e := &ExtClass{
		Name:      x.Name,
		Author:    x.Author,
		Email:     x.Email,
		variables: make(map[string]Node, 32),
		functions: make(map[string]interface {
			WithArgs(nd any, e RxeHandler, args ...any)
			Inject(obj *ExtClass)
			Execute(RxeHandler) any
		}, 32),
	}
	for k, v := range x.functions {
		e.functions[k] = v
	}
	return e
}

func (x *ExtClass) Any(handler RxeHandler) any {
	return "{}"
}

// GetVariables Get variable from ExtClass object
func (x *ExtClass) GetVariables(name string) (Node, bool) {
	v, ok := x.variables[name]
	return v, ok
}

// SetVariables Set variable to ExtClass object
func (x *ExtClass) SetVariables(name string, value Node) {
	x.variables[name] = value
}

// GetFunction fetch function
func (x *ExtClass) GetFunction(name string) (interface {
	WithArgs(nd any, e RxeHandler, args ...any)
	Inject(obj *ExtClass)
	Execute(RxeHandler) any
}, bool) {
	v, ok := x.functions[name]
	return v, ok
}

// SetFunction set function
func (x *ExtClass) SetFunction(name string, value interface {
	WithArgs(nd any, e RxeHandler, args ...any)
	Inject(obj *ExtClass)
	Execute(RxeHandler) any
}) {
	x.functions[name] = value
}

// Type cmd type
func (x *ExtClass) Type() CmdType {
	return ExtClassAstCmd
}

func (x *ExtClass) Execute(e RxeHandler) any {
	return x
}

func (x *ExtClass) String() string {
	return "object(" + x.Name + ")"
}
