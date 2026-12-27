//go:build openbsd || linux

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	inside, host := filepath.Join(dir, "inside"), filepath.Join(dir, "outside")
	if err := os.WriteFile(inside, []byte(marker), 0600); err != nil {
		t.Fatal(err)
	}
	if err := checkFiles(inside, host); err != nil {
		t.Fatal(err)
	}
	if err := checkFiles(inside, inside); err == nil {
		t.Fatal("visible host file accepted")
	}
	if err := checkFiles(host, inside); err == nil {
		t.Fatal("missing marker accepted")
	}
}

func TestLibraries(t *testing.T) {
	libs, err := libraries("0000 rlib 0 1 0 /usr/lib/libc.so.100.1\n/probe")
	if err != nil || len(libs) != 2 || libs[1] != "/usr/lib/libc.so.100.1" {
		t.Fatal(libs, err)
	}
	if _, err = libraries("libc not found"); err == nil {
		t.Fatal("accepted missing libc")
	}
}

func TestChild(t *testing.T) {
	cmd := child("/sandbox", "/host")
	c := cmd.SysProcAttr.Credential
	if cmd.Dir != "/" || cmd.SysProcAttr.Chroot != "/sandbox" || c.Uid == 0 || c.Gid == 0 || len(c.Groups) != 1 || c.Groups[0] != c.Gid || len(cmd.Env) != 1 || cmd.Env[0] != "HOME=/" {
		t.Fatal("unexpected child settings")
	}
}
