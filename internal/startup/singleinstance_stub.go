//go:build !windows

package startup

func AcquireSingleInstance() (alreadyRunning bool, err error) {
	return false, nil
}

func ActivateExistingMainWindow() bool {
	return false
}