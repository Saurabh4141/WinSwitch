package models

// Window represents a detected visible top-level OS window.
//
// Handle is the native HWND stored as a uint64 so it survives the JSON /
// TypeScript boundary (JS has no native pointer type). The Windows layer
// converts it back to a uintptr when calling the OS.
type Window struct {
	Handle      uint64 `json:"handle"`
	Title       string `json:"title"`
	ProcessName string `json:"processName"`
	PID         uint32 `json:"pid"`
}
