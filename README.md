# container-from-scratch

a container isn't really a special thing. it's just a normal linux process with a few kernel tricks applied, namespaces to hide what it can see, cgroups to limit what it can use, and a swapped filesystem. built one from scratch in about 150 lines of go to actually understand that, no docker, no runc, no libraries.

## what it does

- re-execs itself so the kernel can create the child inside fresh namespaces, only possible at process birth, not after
- PID + UTS namespaces, own hostname, can't see the host's processes
- pivot_root into a minimal Alpine rootfs, its own private filesystem
- fresh /proc mounted inside, so `ps` shows only its own processes
- memory + pid limits via cgroups v2, set from the parent using the child's real pid

## proof

- hostname inside says `container`, host says something else
- `ps` inside shows 3 processes, not the host's full list
- `/etc/os-release` inside says Alpine, host is Ubuntu
- a fork bomb inside gets capped by pids.max, host doesn't notice

## run it

needs root, and an extracted alpine minirootfs in a folder called `rootfs` next to the binary

```
go build -o mycontainer main.go
sudo ./mycontainer run /bin/sh
```

## what broke, twice

first attempt, `pivot_root` failed with `invalid argument`. systemd marks the root mount shared by default, and a new mount namespace inherits that unless you make it private first. fixed with one line, remounting `/` as `MS_PRIVATE | MS_REC` before anything else.

second one was worse. ran an older version missing the `CLONE_NEWNS` flag, once from a copy mistake, once from forgetting to rebuild after an edit. without it the container has no private mount namespace, so `pivot_root` pivots the entire host's real root filesystem instead, for every process on the machine. sudo just vanished, alpine doesn't ship it. had to reboot to get the real filesystem back.

neither touched actual data, mount operations only change what's visible where. still a real lesson in blast radius.

## what i'd do differently

always rebuild before rerunning after an edit. and stop on the first error in a chain of mount syscalls instead of printing and continuing, one silent failure early on turned into a much worse one later.

---

inspired by liz rice's containers from scratch talk
