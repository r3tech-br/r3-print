//go:build !windows

package startup

// RegisterRunKey é no-op fora do Windows.
func RegisterRunKey() error {
	return nil
}