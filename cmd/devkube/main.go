package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	var err error
	switch os.Args[1] {
	case "up":
		cfg, perr := parseUp(os.Args[2:], configPath, os.Stderr)
		if perr != nil {
			fmt.Fprintln(os.Stderr, "devkube:", perr)
			os.Exit(2)
		}
		err = up(execRun, httpProbe, productionHost(), cfg, os.Stdout)
	case "down":
		if len(os.Args) != 2 {
			usage()
		}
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
	fmt.Fprintln(os.Stderr, "usage: devkube up [--registry-port N] [--traefik-chart-version V] [--node-image I] | devkube down")
	os.Exit(2)
}

func execRun(stdout io.Writer, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
