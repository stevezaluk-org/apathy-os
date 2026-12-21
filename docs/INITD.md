# Intoduction: initd
Initd is PID 1 for apathy-os and is repsonsible for the typical set of tasks that any other init system would be responsible for. Initd is written in Go, and has a deep dependency on the manifest pre-boot execution environment system, which is the key driver behind bringing the system to a user defined state. I recommend that you read documentation on manifest first, before reading this.

## Why not systemd?
This is an obvious and natural question. I decided against using `systemd` due to the high level of dependencies that it brings in, and its general incomaptability with static compilation. Its worth understanding that this project has taken various shapes throughout its lifecycle, and one of the first goals that I had for this was keeping it as close to static as I can.

This goal has since fallen by the wayside given that Apathy-OS now bundles a traditional, glibc-based toolchain, but this was a heavy driver in the decision. I found that once a Linux Distribution chooses systemd for its init system, it almost always bundles in the rest of the suite of tools that systemd has evolved into. That may be a good thing or a bad thing depending on how you look at it, and given that this is a hot-topic in the Linux Community, I am not here to debate that.

Much of the Linux Community loves to argue about which distribution is best, wether its Fedora, Ubuntu, Arch, Debian, RHEL, etc. The truth is, is that all of the ones that I have listed here (and most of the ones that people use), bundle systemd as its init system and are effectively identical. The only true difference between any of these, is the package manager that comes along with the distribution. Granted, I am being a bit reductive here, but my point with this is that you lose most of your identity when you choose to use systemd.

Now I am not saying this is a bad thing. Production-ready Linux Distributions need a great deal of stability, and systemd has decades of bug fixes, security patches, and contributions. Its the valid choice. It just a choice that I rejected.

For other distribution maintainers, you should probably choose systemd. Re-writing this can bring great deals of pain, as it has brought me.

## Responsibilities
Handling PID 1 comes with a handful of responsibilities thats every init system must implement. The core responsibilities are as listed:

1. Identify the disk that the root filesystem is installed on to, mount it, and switch root to it (while you are still in the initramfs).
2. Reap zombie processes by catching `SIGCHLD`
3. Start system services (usually; and a big one in that)
4. If your distribution supported networked/remote root filesystems, bring networking to a usable-enough state to support this
5. Load kernel modules for the devices connected to the system (or start a service that can)

Initd currently only supports responsibilites 1-3. These are the core ones required for a bare minimum boot. 4-5 are coming eventually but for the time being, they are unsupported.

## Mounting filesystems
You can read more about how filesystems are mounted in the manifest documentation since it is the core library that drives this for initd, but I will discuss this here as well since its a core part of the early boot process.

The first thing that Apathy-OS does when the system boots is identify filesystems to mount. It does this by reading the core manifest config file that is placed on the initramfs. In the default build of Apathy-OS, this is found at `/usr/share/manifest.d/init.yaml`. A manifest config file is a YAML file that describes the desired state of the system, that manifest should go an then reconcile. In this config file, you will almost always find a list of mounts. The exact mounts described in `init.yaml` are listed below:

```yaml
mounts:
  - device: devtmpfs
    filesystemType: devtmpfs
    mountPoint: /dev
    priority: 1

  - device: proc
    filesystemType: proc
    mountPoint: /proc
    priority: 1

  - device: /rootfs.squashfs
    filesystemType: squashfs
    mountPoint: /newroot
    flags: ["ro"]
    loop: true
    priority: 2
```

You can see here that we have 3 mount points htat must be processed. The first two are critical and must be done before the root filesystem is mounted: /dev and /proc. The `/dev/` virtual filesystem provides PID 1 with the ability to process other mount points, as it is common to set a mount points device, to a block device like in the below example:

```yaml:
- device: /dev/sda
  filesystemType: ext4
  mountPoint: /dev
  priority: 1
```

If `/dev` is not mounted yet, then initd will never be able to find the device. The other virtual filesytsem mount that you will see here is `/proc`. This one exists here for one reason, and one reason alone: To enumerate boot arguments. The easiest way of discovering the boot arguments that the kernel was mounted with is by reading `/proc/cmdline`, so this gets mounted here so that these can be enumerated.


### Mounting the root filesystem
There is one additional mount point that has not been discussed here yet, and that is the root filesystem mount. Since Apathy-OS is immutable, its root filesystem is compressed to a squashfs image and is bundled **with the initramfs, in its CPIO archive**. This is very atypical for a linux distribution, since this would mean that you have no easy way of persisting data to the root filesystem. This is actually perfect for our case, an immutable distribution, since we never want to write anything back to the root filesystem anyways. The general idea: Anything in the root filesystem can be hostile, and writing to it at all should either be disabled, or extremely limited.

You may have noticed that we are actually passing a file name to the `device` argument here in the mount-point and that is due to the way that filesystem mounts are processed. For the most part, each filesystem mount listed here just gets passed directly to `mount()` system call, as seen in the manifest code here:

```go
func MountFilesystem(mountPoint *mount.Mount) error {
	source := mountPoint.Device
    // Lots of code omitted here...

    if err := unix.Mount(source, mountPoint.MountPoint, mountPoint.FilesystemType, mountFlags, mountPoint.Options); err != nil {
		return fmt.Errorf("mounting dev %s on %s failed: %v", source, mountPoint.MountPoint, err)
	}
    
    return nil
}
```

This is totally acceptable. since the first argument of the `mount()` system call, accepts the source of your mount point wether that is a device, directory, or a file. It appears strange at first since the yaml key is named `device`, but there is really only so many ways that you can name this without coming up with incredibly obscure labels.

## Zombie Process Reaping

### What is a zombie process and why is this a problem?
Reaping zombie processes is one of the most important responsibilities of PID 1, due to the threat of PID Exhaustion. A zombie process is a process that has exited, but has not been removed from the kernel's process table. When a process exits, the kernel keeps its exit code along with some minimal metadata of the process, so that its parent or another process can call `wait` or `waitpid` to retrieve its exit code.

Nothing by itself handles removing this entry from the kernel's process table, so if the processes parent (or init) does not reap the process, the entry can hang around indefintely. This is a problem since process ID numbers (PIDs) are finite. If enough process entries accumulate without ever being reaped, then new processes cannot start since they cannot be assigned a free PID. 

This usually occurs when a parent process spawns child processes, and the parent fails to reap child processes and exits. In this case, the kernel sends `SIGCHLD` to PID 1 and it becomes our responsibility to clean up after the process.

### Implementation
The implementation of initd's zombie process reaping is defined under `internal/initd/reaper`, and the signal wiring for this is handled under `internal/initd/initd.go` in `SystemInit.EventLoop`.

I wont go through every line of it here since it would consume the majority of this documentation, however the code is very well commented and I encourage reading it if you are interested in how something like this is implemented.


## Service Mangement
Service Management is another core function of PID 1. Realistically, this **could** be delegated to another process entirely to free PID 1 of the responsibility of having to also manage services on top of its existing responsbilities, but this can create a classic "chicken or the egg" problem:

```ascii
If PID 1 starts a process that is supposed to manage other processes (services), then who is responsible for making sure that the process managing processes stays alive?
```

If you thought the above problem statement was confusing, then you are not alone! The easier way of handling this problem is to just **not handle it** and have PID 1 manage services as well. SystemD does exactly this.

### How are services defined?
Services are defined as JSON files under the directory `/usr/share/service.d`. A default install of apathy-os, comes with (at the time of writing this) exactly one service: `agetty`. 

Take a look at the service file below, and its defined fields:

```json
{
  "name": "agetty",
  "exec": "/usr/sbin/agetty",
  "args":[
    "--noreset",
    "--noclear",
    "--issue-file=/etc/issue",
    "--login-program=/usr/bin/login",
    "--keep-baud",
    "115200,57600,38400,9600",
    "tty0",
    "ansi"
  ],
  "env":["PS1=(debug) [$PWD] $"],
  "priority":1,
  "allocate_tty":true,
  "max_restart_count":3
}
```

* `name`: An arbitrary name for the service
* `exec`: The binary you wish to execute, and monitor
* `args`: Command Line Arguments you wish to pass to the service
* `env`: Environment variables that the service should be started with
* `priority`: The priority gate for the service (read manifest's documentation for what this is)
* `allocate_tty`: If set to true, then map stdout, stdin, and stderr for the service so that it can accept input
* `max_restart_count`: The maximum amount of times the service should restart before initd gives up on trying to keep it alive

### Implementation
The implementation for the service manager is defined under `internal/service/*.go`. The whole implementation consists of 3 files and is about ~300 lines of code. Its very rudementary and needs a lot of work still, but for the time being it works and it can start services.