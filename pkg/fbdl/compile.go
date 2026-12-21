package fbdl

import (
	"errors"
	"sync"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/check"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/ins"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/parser"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/reg"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/pkg"
)

// ErrCompileInProgress indicates that another call to [Compile] is still running.
var ErrCompileInProgress = errors.New("fbdl: compilation already in progress")

// Instantiation and registerification share package-level bus settings.
var compileMu sync.Mutex

// Compile compiles the bus named mainName in the file at mainPath.
// The main bus reserves ID and, when addTimestamp is true, TIMESTAMP.
//
// Only one compilation may run at a time in a process. Overlapping calls
// return [ErrCompileInProgress] immediately, even for different buses.
func Compile(mainPath, mainName string, addTimestamp bool) (*fn.Block, map[string]*pkg.Package, error) {
	if !compileMu.TryLock() {
		return nil, nil, ErrCompileInProgress
	}
	defer compileMu.Unlock()

	packages := parser.DiscoverPackages(mainPath)
	if err := parser.ParsePackages(packages); err != nil {
		return nil, nil, err
	}

	bus, insPkgs, err := ins.Instantiate(packages, mainName)
	if err != nil {
		return nil, nil, err
	}

	// Below loop is needed, as map of concrete type cannot be by default treated
	// as map of interfaces, even if the concrete type meets the interface requirements.
	pkgs := map[string]*pkg.Package{}
	for k, v := range insPkgs {
		pkgs[k] = v
	}

	if err := reg.Registerify(bus, addTimestamp); err != nil {
		return nil, nil, err
	}
	if err := check.Bus(bus); err != nil {
		return nil, nil, err
	}

	return bus, pkgs, nil
}
