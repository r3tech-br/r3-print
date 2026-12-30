package version

const Version = "1.3.6"

func UserAgent() string {
	return "R3PrintAgent/" + Version
}
