//
// The RXScript author
// built-in functions

package ast

// registerBuildInClass
// register all inner class
func registerBuildInClass(rxe RxeHandler) {
	rxe.SetFromExtClassDefs("http", NewExtHttpClass())
}
