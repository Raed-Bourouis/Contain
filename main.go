package main

import (
	"fmt"
	"os"
	"os/exec"
	// "os/user"
	"syscall"
)

//docker run <process> <commands>

func main() {
	switch os.Args[1] {
	case "run":
		run()

	case "child":
		child()
	default:
		panic("Invalid option")

	}
}

func run() {
	fmt.Printf("Container : %s\n", os.Args[2])
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS |
			syscall.CLONE_NEWPID |
			syscall.CLONE_NEWUSER |
			syscall.CLONE_NEWNS,

		// Unshareflags: syscall.CLONE_NEWNS | syscall.CLONE_NEWUSER ,

		UidMappings: []syscall.SysProcIDMap{
			{
				ContainerID: 0,
				HostID:      os.Getuid(),
				Size:        1,
			},
		},
		GidMappings: []syscall.SysProcIDMap{
			{
				ContainerID: 0,
				HostID:      os.Getgid(),
				Size:        1,
			},
		},
	}

	cmd.Run()

}

func child() {
	fmt.Printf("Container : %s with pid : %v\n", os.Args[2], os.Getpid())
	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	syscall.Sethostname([]byte("Isolated"))
	syscall.Chroot("/home/raed/CHILD_FS")
	syscall.Chdir("/")

	syscall.Mount("proc", "proc", "proc", 0, "")

	cmd.Run()

	syscall.Unmount("proc", 0)

}
