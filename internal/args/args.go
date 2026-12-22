// Custom package for command line arguments parsing.
package args

var (
	MainBus  string
	MainFile string

	AddTimestamp bool
	Debug        bool

	DumpConsts string
	DumpHTML   string
)

func isValidFlag(f string) bool {
	flags := map[string]bool{
		"-add-timestamp": true,
		"-debug":         true,
		"-help":          true,
		"-version":       true,
	}
	if _, ok := flags[f]; ok {
		return true
	}
	return false
}

func isValidParam(p string) bool {
	params := map[string]bool{
		"-const": true,
		"-html":  true,
		"-main":  true,
	}
	if _, ok := params[p]; ok {
		return true
	}
	return false
}
