package main

import (
	"fmt"
	"os"
	"testing"
)

// testingTB satisfies testing.TB for the test fakes; they only call these four.
type testingTB struct{ testing.TB }

func (testingTB) Helper()                   {}
func (testingTB) Cleanup(func())            {}
func (testingTB) Errorf(f string, a ...any) { fmt.Fprintf(os.Stderr, f+"\n", a...) }
func (testingTB) Fatalf(f string, a ...any) { fmt.Fprintf(os.Stderr, f+"\n", a...); os.Exit(1) }
