//
// The RXScript author
// built-in functions

package ast

import (
	"bytes"
	"io"
	"net/http"
)

func NewExtHttpClass() *ExtClass {
	ec := &ExtClass{
		Name:      "http",
		Author:    "terry",
		Email:     "xeapplee@gmail.com",
		variables: make(map[string]Node, 32),
		functions: make(map[string]interface {
			WithArgs(nd any, e RxeHandler, args ...any)
			Inject(obj *ExtClass)
			Execute(RxeHandler) any
		}, 32),
	}

	// register function
	ec.SetFunction("new", NewHttpCreate())
	ec.SetFunction("setHeader", NewHttpSetHeader())
	ec.SetFunction("do", NewHttpDo())

	return ec
}

// HttpCreate ("GET", "https://baidu.com", null)
type HttpCreate struct {
	FuncDef
	obj *ExtClass
}

func (p *HttpCreate) String() string {
	return "'http(new)'"
}

func NewHttpCreate() *HttpCreate {
	return &HttpCreate{}
}

func (p *HttpCreate) Execute(rxe RxeHandler) any {
	if len(p.Args) < 2 {
		return ThrowSystemError("RXScript: http.new need at least 2 arguments")
	}
	a1 := p.Args[0]
	a2 := p.Args[1]

	var method, url string

	switch m := a1.(type) {
	case *StringDef:
		method = m.Value
	default:
		return ThrowSystemError("RXScript: http.new argument 1 must be a string")
	}

	switch m := a2.(type) {
	case *StringDef:
		url = m.Value
	default:
		return ThrowSystemError("RXScript: http.new argument 2 must be a string")
	}

	var buff []byte
	if len(p.Args) == 3 {
		switch v := p.Args[2].(type) {
		case *StringDef:
			buff = []byte(v.Value)
		case *NullDef:
			buff = nil
		case Node:
			buff = []byte(jsonEncode(v, rxe).Value)
		}
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(buff))
	if err != nil {
		return ThrowSystemError(err)
	}

	obj := p.obj
	obj.SetVariables("req", &GoResource{obj: req})

	return obj
}

func (p *HttpCreate) Inject(obj *ExtClass) {
	p.obj = obj
}

type HttpSetHeader struct {
	FuncDef
	obj *ExtClass
}

func (p *HttpSetHeader) String() string {
	return "'httpSetHeader'"
}

func NewHttpSetHeader() *HttpSetHeader {
	return &HttpSetHeader{}
}

func (p *HttpSetHeader) Inject(obj *ExtClass) {
	p.obj = obj
}

func (p *HttpSetHeader) Execute(rxe RxeHandler) any {
	if len(p.Args) < 2 {
		return ThrowSystemError("RXScript: http.setHeader need at least 2 arguments")
	}
	ky := p.Args[0]
	vl := p.Args[1]

	var key, v string

	switch k := ky.(type) {
	case *StringDef:
		key = k.Value
	default:
		return ThrowSystemError("RXScript: http.setHeader argument 1 must be a string")
	}

	switch ve := vl.(type) {
	case *StringDef:
		v = ve.Value
	default:
		return ThrowSystemError("RXScript: http.setHeader argument 2 must be a string")
	}

	var req, _ = p.obj.GetVariables("req")
	gr := req.(*GoResource)
	request := gr.obj.(*http.Request)
	request.Header.Set(key, v)

	return p.obj
}

type HttpDo struct {
	FuncDef
	obj *ExtClass
}

func (p *HttpDo) String() string {
	return "'httpDo'"
}

func NewHttpDo() *HttpDo {
	return &HttpDo{}
}

func (p *HttpDo) Inject(obj *ExtClass) {
	p.obj = obj
}

func (p *HttpDo) Execute(rxe RxeHandler) any {
	req, _ := p.obj.GetVariables("req")
	gr := req.(*GoResource)
	request := gr.obj.(*http.Request)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return ThrowSystemError(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return ThrowSystemError(err)
	}
	httpResponse := NewExtHttpResponseClass()
	httpResponse.SetVariables(`resp`, &StringDef{Value: string(body)})
	httpResponse.SetVariables(`response`, &GoResource{obj: response})

	return httpResponse
}

// NewExtHttpResponseClass http.response class
func NewExtHttpResponseClass() *ExtClass {
	ec := &ExtClass{
		Name:      "httpResponse",
		Author:    "terry",
		Email:     "xeapplee@gmail.com",
		variables: make(map[string]Node, 32),
		functions: make(map[string]interface {
			WithArgs(nd any, e RxeHandler, args ...any)
			Inject(obj *ExtClass)
			Execute(RxeHandler) any
		}, 32),
	}

	// register function
	ec.SetFunction("headers", NewHttpResponseHeaders())
	ec.SetFunction("data", NewHttpResponseDataBuff())

	return ec
}

type HttpResponseHeaders struct {
	FuncDef
	obj *ExtClass
}

func (p *HttpResponseHeaders) String() string {
	return "'httpResponseHeaders'"
}

func NewHttpResponseHeaders() *HttpResponseHeaders {
	return &HttpResponseHeaders{}
}

func (p *HttpResponseHeaders) Inject(obj *ExtClass) {
	p.obj = obj
}

func (p *HttpResponseHeaders) Execute(rxe RxeHandler) any {
	resp, _ := p.obj.GetVariables("response")
	gr := resp.(*GoResource)
	response := gr.obj.(*http.Response)
	return toNodeValue(response.Header, rxe)
}

type HttpResponseDataBuff struct {
	FuncDef
	obj *ExtClass
}

func (p *HttpResponseDataBuff) String() string {
	return "'httpResponseDataBuff'"
}

func NewHttpResponseDataBuff() *HttpResponseDataBuff {
	return &HttpResponseDataBuff{}
}

func (p *HttpResponseDataBuff) Inject(obj *ExtClass) {
	p.obj = obj
}

func (p *HttpResponseDataBuff) Execute(rxe RxeHandler) any {
	resp, _ := p.obj.GetVariables("resp")
	return resp
}
