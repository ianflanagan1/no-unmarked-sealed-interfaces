// Package single marks a sealed interface declared alone in a group.
package single

//sumtype:decl
type (
	// Alone is the only type of its declaration.
	Alone interface{ isAlone() }
)
