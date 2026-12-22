package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/args"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/check"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/ins"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/parser"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/reg"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/viz"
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

	if strings.EqualFold(filepath.Ext(args.MainFile), ".json") {
		data, err := os.ReadFile(args.MainFile)
		if err != nil {
			log.Fatal(err)
		}
		if err := viz.WriteHTML(os.Stdout, data); err != nil {
			log.Fatalf("%s: %v", args.MainFile, err)
		}
		return
	}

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

	jsonBytes := bus.ToJSON()
	if args.DumpHTML != "" {
		f, err := os.Create(args.DumpHTML)
		if err != nil {
			log.Fatal(err)
		}
		if err := viz.WriteHTML(f, jsonBytes); err != nil {
			log.Fatalf("dump HTML %q: %v", args.DumpHTML, err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}

	fmt.Printf("%s", string(jsonBytes))
}
