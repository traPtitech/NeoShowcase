// Package fakes plays the systems outside of NeoShowcase - git hosts, the container platform, the builder and so on -
// in memory, so that the actual gateway and controller can be run without them in end-to-end tests
// (dashboard/e2e/README.md).
//
// Everything that a user could not do through NeoShowcase is done through the methods of the fakes,
// which Control exposes to the tests over HTTP.
package fakes
