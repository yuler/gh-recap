package main

// Version is overridden at link time with -ldflags "-X main.Version=...".
// Release tags use values like "v1.0.3"; local builds use git describe.
var Version = "dev"
