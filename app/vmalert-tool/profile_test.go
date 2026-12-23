package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/urfave/cli/v2"
)

func TestProfiler(t *testing.T) {
	dir := t.TempDir()
	fs := flag.NewFlagSet("unittest", flag.ContinueOnError)
	for _, f := range profileFlags {
		if err := f.Apply(fs); err != nil {
			t.Fatalf("cannot apply flag: %s", err)
		}
	}
	names := []string{"cpuprofile", "memprofile", "blockprofile", "mutexprofile", "trace"}
	var args []string
	for _, name := range names {
		args = append(args, "-"+name+"="+filepath.Join(dir, name))
	}
	if err := fs.Parse(args); err != nil {
		t.Fatalf("cannot parse flags: %s", err)
	}
	c := cli.NewContext(cli.NewApp(), fs, nil)

	var p profiler
	if err := p.start(c); err != nil {
		t.Fatalf("cannot start profiles: %s", err)
	}
	if err := p.stop(); err != nil {
		t.Fatalf("cannot stop profiles: %s", err)
	}
	for _, name := range names {
		fi, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("missing %s: %s", name, err)
		}
		if fi.Size() == 0 {
			t.Fatalf("empty %s", name)
		}
	}
}
