package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/internal/patchroundtrip"
)

const (
	originalName     = "original.alb"
	planName         = "plan.json"
	privateFile      = 0600
	privateDirectory = 0700
)

func readALB(path string) (*backup.File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	file, err := backup.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return file, nil
}

func writeNew(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, privateFile)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	return errors.Join(writeErr, file.Sync(), file.Close())
}

func planDirectory(directory, baseline, domain, profile string) error {
	var original *backup.File
	var err error
	if baseline == "" {
		original, err = patchroundtrip.Fixture(domain == "cabinet")
	} else {
		original, err = readALB(baseline)
	}
	if err != nil {
		return err
	}
	plan, err := patchroundtrip.NewPlan(original, domain, profile)
	if err != nil {
		return err
	}
	data, err := original.Encode()
	if err != nil {
		return err
	}
	manifest, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return err
	}
	if err := os.Mkdir(directory, privateDirectory); err != nil {
		return err
	}
	if err := writeNew(filepath.Join(directory, originalName), data); err != nil {
		return err
	}
	for _, bank := range plan.Banks {
		if err := writeNew(filepath.Join(directory, bank.File), data); err != nil {
			return err
		}
	}
	return writeNew(filepath.Join(directory, planName), manifest)
}

func verifyDirectory(directory string) (*backup.File, []*backup.File, error) {
	original, err := readALB(filepath.Join(directory, originalName))
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(filepath.Join(directory, planName))
	if err != nil {
		return nil, nil, err
	}
	var manifest patchroundtrip.Plan
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, nil, err
	}
	plan, err := patchroundtrip.NewPlan(original, manifest.Domain, manifest.Profile)
	if err != nil {
		return nil, nil, err
	}
	if !reflect.DeepEqual(plan, manifest) {
		return nil, nil, fmt.Errorf("manifest differs from the deterministic matrix")
	}
	var banks []*backup.File
	for _, bank := range plan.Banks {
		candidate, err := readALB(filepath.Join(directory, bank.File))
		if err != nil {
			return nil, nil, err
		}
		if err := patchroundtrip.Verify(original, candidate, plan.Domain, bank); err != nil {
			return nil, nil, fmt.Errorf("%s %s: %w", plan.Domain, bank.File, err)
		}
		fmt.Printf("%s %s: all %d rows and unrelated ALB data verified\n", plan.Domain, bank.File, len(bank.Rows))
		banks = append(banks, candidate)
	}
	return original, banks, nil
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: patch-roundtrip plan|verify|capture|pedal [flags]")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	directory := flags.String("dir", "", "round-trip directory")
	switch args[0] {
	case "plan":
		domain := flags.String("domain", "", "amp, noise, loop, cabinet, eq, or ambience")
		profile := flags.String("profile", patchroundtrip.Smoke, "smoke or full")
		baseline := flags.String("baseline", "", "original ALB; omit to use the committed FRESH.alb fixture")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *directory == "" || flags.NArg() != 0 {
			return fmt.Errorf("plan requires -dir")
		}
		return planDirectory(*directory, *baseline, *domain, *profile)
	case "verify":
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *directory == "" || flags.NArg() != 0 {
			return fmt.Errorf("verify requires -dir")
		}
		_, _, err := verifyDirectory(*directory)
		return err
	case "capture":
		output := flags.String("out", "", "new ALB file for the original backup")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *output == "" || flags.NArg() != 0 {
			return fmt.Errorf("capture requires -out")
		}
		return capture(*output)
	case "pedal":
		writeDevice := flags.Bool("write-device", false, "allow temporary writes followed by restoration")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *directory == "" || !*writeDevice || flags.NArg() != 0 {
			return fmt.Errorf("pedal requires -dir and -write-device")
		}
		return verifyPedal(*directory)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
