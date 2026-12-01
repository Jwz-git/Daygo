// Package platform is the port boundary between Go Core and the host operating
// system. It declares interfaces and value types only — the implementation-
// independent half of docs/05 §5.7 and docs/06 — and holds NO implementation.
//
// The rules this package exists to enforce:
//
//   - Go Core stays buildable and testable with CGO_ENABLED=0 on Linux. Nothing
//     here may import Wails, a macOS framework, or any adapter implementation.
//   - Business code never knows whether the adapter is in-process, out-of-process
//     or a native host — it holds a Capture/Media/System/Secrets/Updater and
//     nothing more.
//   - The final adapter form has no decision record yet (docs/09 §9.8 #1).
//     Only implementation-independent semantics belong in this contract.
//
// Adapters live in darwin and windows; Linux Capture and System are
// unsupported stubs chosen by factory. The fake (every OS) runs the shared
// platformtest contract suite; the real adapters are covered by their own
// package tests and native smokes. An interface the fake passes but a real
// adapter has not run against is not considered verified — docs/06 §6.5.
package platform
