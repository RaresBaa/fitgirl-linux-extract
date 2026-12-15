// setup-recipe prints the install steps (extract / command / remove) recovered
// from a FitGirl setup.exe's compiled PascalScript, in the installer's order.
//
//	setup-recipe /path/to/setup.exe     human-readable listing
//	setup-recipe -0 /path/to/setup.exe  machine-readable: one record per
//	    step, 8 NUL-terminated fields each (kind, source, dest, filter,
//	    program, args, workdir, optional as 0/1), then one "manifest" record
//	    with the checksum file's path in the source field
package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/lucasew/garotafitness/setupdata"
)

func main() {
	nul := len(os.Args) == 3 && os.Args[1] == "-0"
	if len(os.Args) != 2 && !nul {
		fmt.Fprintln(os.Stderr, "usage: setup-recipe [-0] <setup.exe>")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[len(os.Args)-1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	info, err := setupdata.Scan(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if nul {
		w := bufio.NewWriter(os.Stdout)
		for _, op := range info.Operations {
			opt := "0"
			if op.Optional {
				opt = "1"
			}
			for _, s := range []string{op.Kind, op.Source, op.Dest, op.Filter, op.Program, op.Args, op.WorkDir, opt} {
				w.WriteString(s)
				w.WriteByte(0)
			}
		}
		for _, s := range []string{"manifest", info.ManifestPath, "", "", "", "", "", "0"} {
			w.WriteString(s)
			w.WriteByte(0)
		}
		if err := w.Flush(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	for i, op := range info.Operations {
		fmt.Printf("%2d %-8s src=%q dst=%q filt=%q prog=%q args=%q wd=%q opt=%v\n",
			i, op.Kind, op.Source, op.Dest, op.Filter, op.Program, op.Args, op.WorkDir, op.Optional)
	}
	fmt.Println("manifest:", info.ManifestPath)
}
