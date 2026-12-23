package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"runtime/trace"

	"github.com/urfave/cli/v2"
)

// Profile flags, the idiom of `go test`: each one names a file that is written when the command ends.
var profileFlags = []cli.Flag{
	&cli.StringFlag{Name: "cpuprofile", Usage: "write a CPU profile to this file"},
	&cli.StringFlag{Name: "memprofile", Usage: "write a heap profile (in use and allocated) to this file at the end"},
	&cli.StringFlag{Name: "blockprofile", Usage: "write a profile of the time that goroutines wait on channels and locks"},
	&cli.StringFlag{Name: "mutexprofile", Usage: "write a profile of mutex contention"},
	&cli.StringFlag{Name: "trace", Usage: "write an execution trace (go tool trace)"},
}

type profiler struct {
	cpu, trace                    *os.File
	memPath, blockPath, mutexPath string
}

// start starts the profiles that the flags ask for. If it fails, stop still closes the profiles that started.
func (p *profiler) start(c *cli.Context) error {
	p.memPath = c.String("memprofile")
	p.blockPath = c.String("blockprofile")
	p.mutexPath = c.String("mutexprofile")
	if p.blockPath != "" {
		runtime.SetBlockProfileRate(1)
	}
	if p.mutexPath != "" {
		runtime.SetMutexProfileFraction(1)
	}
	if path := c.String("cpuprofile"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			return errors.Join(err, f.Close())
		}
		p.cpu = f
	}
	if path := c.String("trace"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		if err := trace.Start(f); err != nil {
			return errors.Join(err, f.Close())
		}
		p.trace = f
	}
	return nil
}

func writeProfile(name, path string) error {
	if path == "" {
		return nil
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if name == "heap" {
		runtime.GC() // The in-use numbers are from the last GC.
	}
	return errors.Join(pprof.Lookup(name).WriteTo(f, 0), f.Close())
}

// stop writes all the profiles. It runs also when a test fails. It does not run when unittest calls
// logger.Fatalf, because os.Exit does not return.
func (p *profiler) stop() error {
	var errs []error
	if p.cpu != nil {
		pprof.StopCPUProfile()
		errs = append(errs, p.cpu.Close())
		p.cpu = nil
	}
	if p.trace != nil {
		trace.Stop()
		errs = append(errs, p.trace.Close())
		p.trace = nil
	}
	errs = append(errs,
		writeProfile("heap", p.memPath),
		writeProfile("block", p.blockPath),
		writeProfile("mutex", p.mutexPath),
	)
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("cannot write profiles: %w", err)
	}
	return nil
}
