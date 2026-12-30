package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) != 2 {
		usage()
	}

	var err error
	switch os.Args[1] {
	case "up":
		err = up(execRun, httpProbe, productionHost(), os.Stdout)
	case "down":
		err = down(execRun, os.Stdout)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "devkube:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: devkube up|down")
	os.Exit(2)
}

func execRun(stdout io.Writer, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
