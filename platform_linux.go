package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
)

func quiet(c *exec.Cmd)      {}
func kill(c *exec.Cmd) error { return c.Process.Kill() }
func folder() string         { f, _ := filepath.Abs("Downloads"); return f }
func openFolder()            {}
func launch(s string)        { fmt.Println(s) }
func browse() string         { return folder() }
