package nounmarkedsealedinterfaces_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-analyzer-no-unmarked-sealed-interfaces/nounmarkedsealedinterfaces"
)

// Fixtures live under testdata/src at dotted import paths, such as
// example.com/sealed, so that they don't count as the standard library's.

func run(t *testing.T, pkg string) {
	t.Helper()
	analysistest.Run(t, analysistest.TestData(), nounmarkedsealedinterfaces.NewAnalyzer(), pkg)
}

func TestASealedInterfaceWithoutASumtypeDeclCommentIsReportedAndAMarkedOrOpenOneIsNot(t *testing.T) {
	run(t, "example.com/sealed")
}

func TestTheMarkOnAOneTypeDeclarationMayStandAboveTheTypeKeyword(t *testing.T) {
	run(t, "example.com/single")
}
