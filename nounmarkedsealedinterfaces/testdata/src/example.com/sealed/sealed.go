// Package sealed holds sealed interfaces, marked and unmarked, where
// gochecksumtype reads a mark: from a type declaration's own doc comment, a
// line that starts //sumtype:decl, for the last type the declaration names.
package sealed

type Unmarked interface{ isUnmarked() } // want `Unmarked is sealed, so it's a closed family; add a //sumtype:decl comment`

// Marked is a closed family.
//
//sumtype:decl
type Marked interface{ isMarked() }

// MarkedWithANote has text after the mark, which gochecksumtype still reads.
//
//sumtype:decl the shapes a canvas draws
type MarkedWithANote interface{ isMarkedWithANote() }

type (
	// InGroup carries the mark on its own doc comment inside a group, which
	// gochecksumtype doesn't read.
	//
	//sumtype:decl
	InGroup interface{ isInGroup() } // want `InGroup is sealed`
)

// A mark above a group of two marks only the last of them.
//
//sumtype:decl
type (
	FirstOfTwo  interface{ isFirstOfTwo() } // want `FirstOfTwo is sealed`
	SecondOfTwo interface{ isSecondOfTwo() }
)

// Spaced has a space after the slashes, which gochecksumtype doesn't read.
//
// sumtype:decl
type Spaced interface{ isSpaced() } // want `Spaced is sealed`

// MixedMethods has an exported method beside an unexported one, so it is
// sealed too.
type MixedMethods interface { // want `MixedMethods is sealed`
	Area() float64
	isMixed()
}

// Open is an interface any package can implement.
type Open interface{ Area() float64 }

// Struct isn't an interface.
type Struct struct{}
