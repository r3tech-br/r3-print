package version

const Version = "1.3.3"

func UserAgent() string {
	return "R3PrintAgent/" + Version
}
