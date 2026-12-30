package printers

// listNamesWhenEnumNeedsNoBuffer trata EnumPrintersW com bytesNeeded=0 (sem acessar buf[0]).
func listNamesWhenEnumNeedsNoBuffer(needed, returned uint32) (list []string, handled bool, fail bool) {
	if needed != 0 {
		return nil, false, false
	}
	if returned == 0 {
		return []string{}, true, false
	}
	return nil, true, true
}