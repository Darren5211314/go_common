//go:build !windows && !linux

package ddevice

func collectPlatform() (*Info, error) {
	return &Info{}, nil
}
