// Command go-analyzer-no-unmarked-sealed-interfaces runs the
// nounmarkedsealedinterfaces analyzer. Run it on the pattern ./... to read the
// module's own packages, test files among them.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-unmarked-sealed-interfaces/nounmarkedsealedinterfaces"
)

func main() {
	singlechecker.Main(nounmarkedsealedinterfaces.NewAnalyzer())
}
