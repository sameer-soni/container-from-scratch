package main

import(
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

func main(){
	switch os.Args[1]{
		case "run":
			run()
		case "child":
			child()
	}
}

func run(){
	fmt.Println("run() is executing at pid:", os.Getpid())

	childArgs := append([]string{"child"}, os.Args[2:]...)

	cmd:= exec.Command("/proc/self/exe", childArgs...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWPID | syscall.CLONE_NEWUTS | syscall.CLONE_NEWNS,
	}
	cmd.Stdin=os.Stdin
	cmd.Stdout=os.Stdout
	cmd.Stderr=os.Stderr

	cgroupPath := "/sys/fs/cgroup/mycontainer"
	err := os.MkdirAll(cgroupPath, 0755)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(cgroupPath+"/memory.max", []byte("100M"), 0644)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(cgroupPath+"/pids.max", []byte("64"), 0644)
	if err != nil {
		panic(err)
	}

	err = cmd.Start()
	if err != nil {
		panic(err)
	}

	pid := cmd.Process.Pid
	err = os.WriteFile(cgroupPath+"/cgroup.procs", []byte(strconv.Itoa(pid)), 0644)
	if err != nil {
		panic(err)
	}

	err = cmd.Wait()
	if err != nil {
		panic(err)
	}

	os.Remove(cgroupPath)
}

func child() {
	err := syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, "")
	if err != nil {
		fmt.Println("make private failed:", err)
	}

	err = syscall.Sethostname([]byte("container"))
	if err!=nil{
		fmt.Println("sethostname failed:", err)
	}

	fmt.Println("child() is executing at pid:", os.Getpid())

	rootfs := "rootfs"

	err = syscall.Mount(rootfs, rootfs, "", syscall.MS_BIND, "")
	if err!=nil{
		fmt.Println("mount failed:", err)
	}

	err = os.MkdirAll(rootfs+"/oldrootfs", 0700)
	if err!=nil{
		fmt.Println("oldrootfs dir make failed:", err)
	}

	err = syscall.PivotRoot(rootfs, rootfs+"/oldrootfs")

	if err!=nil{
		fmt.Println("pivot root failed:", err)
	}


	err = os.Chdir("/")

	if err!=nil{
		fmt.Println("ch dir failed:", err)
	}

	err = syscall.Mount("proc", "/proc", "proc", 0, "")
	if err!=nil{
		fmt.Println("proc mount failed:", err)
	}

	err = syscall.Unmount("/oldrootfs", syscall.MNT_DETACH)
	if err!=nil{
		fmt.Println("unmount oldrootfs failed:", err)
	}

	err = os.RemoveAll("/oldrootfs")
	if err!=nil{
		fmt.Println("remove all feailed:", err)
	}

	cmd:= exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin=os.Stdin
	cmd.Stdout=os.Stdout
	cmd.Stderr=os.Stderr


	err= cmd.Run()
	if err != nil {
		panic(err)
	}

}
