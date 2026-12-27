//go:build openbsd || linux

// Standalone experiment. Only run trusted builds in a disposable VM.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

const marker = "inside rootfs\n"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) == 3 && os.Args[1] == "probe" {
		return probe(os.Args[2])
	}
	if len(os.Args) != 1 || os.Geteuid() != 0 {
		return errors.New("run the experiment as root without arguments")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// /tmp and /var may be mounted noexec on OpenBSD.
	dir, err := os.MkdirTemp("/usr/local", "opendepler-")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			fmt.Fprintln(os.Stderr, "cleanup:", err)
		}
	}()
	root := filepath.Join(dir, "root")
	if err = os.Mkdir(root, 0755); err != nil {
		return err
	}
	host := filepath.Join(dir, "host-only")
	if err = os.WriteFile(host, []byte("outside"), 0644); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(root, "inside"), []byte(marker), 0444); err != nil {
		return err
	}
	if err = copyFile(exe, filepath.Join(root, "probe")); err != nil {
		return err
	}
	if runtime.GOOS == "openbsd" {
		out, err := exec.Command("/usr/bin/ldd", exe).CombinedOutput()
		if err != nil {
			return fmt.Errorf("ldd: %w: %s", err, out)
		}
		libs, err := libraries(string(out))
		if err != nil {
			return err
		}
		for _, lib := range libs {
			if err = copyFile(lib, filepath.Join(root, lib)); err != nil {
				return err
			}
		}
	}
	cmd := child(root, host)
	return cmd.Run()
}

func libraries(output string) ([]string, error) {
	libs := []string{"/usr/libexec/ld.so"}
	for _, field := range strings.Fields(output) {
		if filepath.Dir(field) == "/usr/lib" && strings.Contains(filepath.Base(field), ".so.") {
			libs = append(libs, field)
		}
	}
	if len(libs) == 1 {
		return nil, fmt.Errorf("no base libraries in ldd output: %s", output)
	}
	return libs, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err = os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0555)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

func child(root, host string) *exec.Cmd {
	cmd := exec.Command("/probe", "probe", host)
	cmd.Dir = "/"
	cmd.Env = []string{"HOME=/"}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Chroot: root, Credential: &syscall.Credential{Uid: 32767, Gid: 32767, Groups: []uint32{32767}}}
	return cmd
}

func probe(host string) error {
	groups, err := os.Getgroups()
	if err != nil {
		return err
	}
	if os.Getuid() != 32767 || os.Geteuid() != 32767 || os.Getgid() != 32767 || os.Getegid() != 32767 {
		return errors.New("unexpected credentials")
	}
	for _, g := range groups {
		if g != 32767 {
			return fmt.Errorf("unexpected group %d", g)
		}
	}
	if err = checkFiles("/inside", host); err != nil {
		return err
	}
	fmt.Printf("PASS uid=%d gid=%d inside=readable host=absent\n", os.Getuid(), os.Getgid())
	return nil
}

func checkFiles(inside, host string) error {
	b, err := os.ReadFile(inside)
	if err != nil {
		return err
	}
	if string(b) != marker {
		return errors.New("wrong marker")
	}
	if _, err = os.Stat(host); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("expected ENOENT for host file, got %v", err)
	}
	return nil
}
