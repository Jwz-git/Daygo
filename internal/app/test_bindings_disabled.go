//go:build production && !daygo_test_tools

package app

// Production builds ship without the test page and refuse its bindings.
const testBindingsEnabled = false
