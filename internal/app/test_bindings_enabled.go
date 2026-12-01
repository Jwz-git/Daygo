//go:build !production || daygo_test_tools

package app

// Development, test and opt-in QA builds keep the test-only bindings.
const testBindingsEnabled = true
