package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/args"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/check"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/ins"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/parser"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/reg"
)

var printDebug bool = false

type Logger struct{}

func (l Logger) Write(p []byte) (int, error) {
	print := true

	if len(p) > 4 && string(p)[:5] == "debug" {
		print = printDebug
	}

	if print {
		fmt.Fprint(os.Stderr, string(p))
	}

	return len(p), nil
}

func main() {
	logger := Logger{}
	log.SetOutput(logger)
	log.SetFlags(0)

	args.Parse()

	printDebug = args.Debug

	packages := parser.DiscoverPackages(args.MainFile)
	err := parser.ParsePackages(packages)
	if err != nil {
		log.Fatalf("%v", err)
	}

	bus, pkgsConsts, err := ins.Instantiate(packages, args.MainBus)
	if err != nil {
		log.Fatalf("%v", err)
	}

	if bus != nil {
		if err := reg.Registerify(bus, args.AddTimestamp); err != nil {
			log.Fatal(err)
		}
	}

	err = check.Bus(bus)
	if err != nil {
		log.Fatal(err)
	}

	if args.DumpConsts != "" {
		f, err := os.Create(args.DumpConsts)
		if err != nil {
			panic(err)
		}

		byteArray, err := json.MarshalIndent(pkgsConsts, "", "  ")
		if err != nil {
			log.Fatalf("marshal packages constants: %v", err)
		}

		_, err = f.Write(byteArray)
		if err != nil {
			log.Fatalf("dump packages constants: %v", err)
		}

		err = f.Close()
		if err != nil {
			log.Fatalf("dump packages constants: %v", err)
		}
	}

	// Dump registerification results to stdout
	jsonBytes := bus.ToJSON()
	fmt.Printf("%s", string(jsonBytes))
}
