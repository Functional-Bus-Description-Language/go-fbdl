// Package ins implements code responsible for instantiation.
package ins

import (
	"fmt"
	"log"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/pkg"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/parser"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/token"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/util"
)

const dfltBusWidth int64 = 32

var busWidth int64

func setBusWidth(main *parser.Inst) error {
	// Resolve the width before instantiating any of the bus's children.
	chain := resolveToBaseType(main)
	for i, typ := range chain {
		if prop, ok := typ.Props().Get("width"); ok {
			if i+1 < len(chain) {
				defer typ.SetResolvedArgs(typ.ResolvedArgs())
				typ.SetResolvedArgs(chain[i+1].ResolvedArgs())
			}
			return evalBusWidth(typ, prop)
		}
	}
	busWidth = dfltBusWidth
	return nil
}

func evalBusWidth(typ parser.Functionality, prop parser.Prop) error {
	v, err := prop.Value.Eval()
	if err != nil {
		return fmt.Errorf(
			"%s:%s: cannot evaluate main bus 'width' property",
			typ.File().Path, prop.Loc(),
		)
	}

	if vi, ok := v.(types.Int); ok {
		busWidth = int64(vi)
	} else {
		return fmt.Errorf(
			"%s:%s: main bus 'width' property must be of integer type, current type %s",
			typ.File().Path, prop.Loc(), v.Type(),
		)
	}

	return nil
}

// Instantiate main bus within given packages scope.
// MainName is the name of the main bus.
func Instantiate(packages parser.Packages, mainName string) (*fn.Block, map[string]*pkg.Package, error) {
	main, err := packages["main"][0].GetInst(mainName)
	if err != nil {
		return nil, nil, err
	}
	log.Printf("debug: instantiating '%s' as the main bus", mainName)

	err = resolveArgLists(packages)
	if err != nil {
		log.Fatalf("%v", err)
	}

	err = setBusWidth(main)
	if err != nil {
		log.Fatalf("%v", err)
	}

	var mainBus *fn.Block

	for pkgName, pkgs := range packages {
		for _, pkg := range pkgs {
			for _, symbol := range pkg.Symbols() {
				name := symbol.Name()
				prsFn, ok := symbol.(parser.Functionality)
				if !ok {
					continue
				}

				if name != mainName && util.IsBaseType(prsFn.Type()) {
					continue
				}

				f := insFunctionality(prsFn)

				if pkgName == "main" && name == mainName {
					mainBus = f.(*fn.Block)
				}
			}
		}
	}

	pkgs := constifyPackages(packages)

	return mainBus, pkgs, nil
}

func insFunctionality(pf parser.Functionality) fn.Functionality {
	typeChain := resolveToBaseType(pf)

	var f fn.Functionality
	var err error

	typ := typeChain[0].Type()
	switch typ {
	case "blackbox":
		f, err = insBlackbox(typeChain)
	case "block", "bus":
		f, err = insBlock(typeChain)
	case "config":
		f, err = insConfig(typeChain)
	case "group":
		f, err = insGroup(typeChain)
	case "irq":
		f, err = insIrq(typeChain)
	case "mask":
		f, err = insMask(typeChain)
	case "param":
		f, err = insParam(typeChain)
	case "proc":
		f, err = insProc(typeChain)
	case "return":
		f, err = insReturn(typeChain)
	case "static":
		f, err = insStatic(typeChain)
	case "status":
		f, err = insStatus(typeChain)
	case "stream":
		f, err = insStream(typeChain)
	default:
		panic("should never happen")
	}

	if err != nil {
		if e, ok := err.(token.Error); ok {
			err = parser.NewError(e, pf.File())
		}
		log.Fatalf("%v", err)
	}

	return f
}

func resolveToBaseType(f parser.Functionality) []parser.Functionality {
	typeChain := []parser.Functionality{}

	if !util.IsBaseType(f.Type()) {
		var s parser.Symbol
		var err error
		if f.Scope() != nil {
			s, err = f.Scope().GetType(f.Type())
		} else {
			s, err = f.File().GetType(f.Type())
		}
		if err != nil {
			log.Fatalf(
				"%s:%d:%d: %v",
				f.File().Path, f.Line(), f.Col(), err,
			)
		}
		typeFn := s.(parser.Functionality)

		typeChain = append(typeChain, resolveToBaseType(typeFn)...)
	}

	typeChain = append(typeChain, f)
	return typeChain
}
