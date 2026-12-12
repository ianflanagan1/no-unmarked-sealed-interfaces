// Package nounmarkedsealedinterfaces reports a sealed interface that
// gochecksumtype doesn't check.
//
// An interface is sealed when it has an unexported method: only its own
// package can implement it, so its variants are known, and it is a closed
// family. gochecksumtype reports a type switch on a family that leaves out a
// variant, but only for an interface it reads a mark for: a line of a type
// declaration's own doc comment that starts with //sumtype:decl, which marks
// the last type the declaration names. A mark on a type's doc comment inside
// a group, or above a group for any type but its last, isn't read. This
// analyzer reports each sealed interface that isn't so marked, so that every
// closed family is one gochecksumtype checks.
package nounmarkedsealedinterfaces

import (
	"flag"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// NewAnalyzer returns the analyzer.
func NewAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "nounmarkedsealedinterfaces",
		Doc:              "reports a sealed interface, one with an unexported method, that no //sumtype:decl comment marks for gochecksumtype",
		Requires:         nil,
		URL:              "",
		Flags:            *flag.NewFlagSet("nounmarkedsealedinterfaces", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				for _, decl := range file.Decls {
					checkDecl(pass, decl)
				}
			}
			return nil, nil
		},
	}
}

// checkDecl reports each sealed interface decl declares that its mark, if
// it has one, doesn't reach.
func checkDecl(pass *analysis.Pass, decl ast.Decl) {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.TYPE {
		return
	}
	marked := lastTypeSpec(gen)
	if !isMarked(gen.Doc) {
		marked = nil
	}
	for _, spec := range gen.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if !ok || typeSpec == marked || !isSealed(pass.TypesInfo.Defs[typeSpec.Name]) {
			continue
		}
		pass.Reportf(typeSpec.Pos(),
			"%s is sealed, so it's a closed family; add a //sumtype:decl comment so gochecksumtype checks switches on it: on the doc comment of a type declaration of its own, since gochecksumtype reads one only there",
			typeSpec.Name.Name)
	}
}

// lastTypeSpec returns the last type gen declares, the one gochecksumtype
// takes a mark above gen for.
func lastTypeSpec(gen *ast.GenDecl) *ast.TypeSpec {
	var last *ast.TypeSpec
	for _, spec := range gen.Specs {
		if typeSpec, ok := spec.(*ast.TypeSpec); ok {
			last = typeSpec
		}
	}
	return last
}

// isMarked reports whether a line of doc starts //sumtype:decl, as
// gochecksumtype tests it.
func isMarked(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, comment := range doc.List {
		if strings.HasPrefix(comment.Text, "//sumtype:decl") {
			return true
		}
	}
	return false
}

// isSealed reports whether obj names an interface with an unexported
// method.
func isSealed(obj types.Object) bool {
	if obj == nil {
		return false
	}
	iface, ok := obj.Type().Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for method := range iface.Methods() {
		if !method.Exported() {
			return true
		}
	}
	return false
}
