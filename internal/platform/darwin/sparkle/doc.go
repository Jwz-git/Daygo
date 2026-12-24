// Package sparkle adapts Sparkle 2 to platform.Updater and presents its updates
// in Daygo's own window.
//
// It is separate from package darwin because its Objective-C uses ARC: cgo
// merges #cgo CFLAGS across a package, and darwin's other Objective-C counts
// references by hand. Without the daygo_updater tag the package is empty.
package sparkle
