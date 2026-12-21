# Philosophy & Why
When I first told some of my co-workers about this project that I was pursuing, I got numerous questions on why I chose to do this in the first place. Its a fair question. I mean the Linux Community seemingly produces a never ending supply of Linux Distributions each outfitted with there very own community, tooling, package distribution, and use case.

More here...

## Design Choices

### Why not systemd?
This is an obvious and natural question. I decided against using `systemd` due to the high level of dependencies that it brings in, and its general incomaptability with static compilation. Its worth understanding that this project has taken various shapes throughout its lifecycle, and one of the first goals that I had for this was keeping it as close to static as I can.

This goal has since fallen by the wayside given that Apathy-OS now bundles a traditional, glibc-based toolchain, but this was a heavy driver in the decision. I found that once a Linux Distribution chooses systemd for its init system, it almost always bundles in the rest of the suite of tools that systemd has evolved into. That may be a good thing or a bad thing depending on how you look at it, and given that this is a hot-topic in the Linux Community, I am not here to debate that.

Much of the Linux Community loves to argue about which distribution is best, whether its Fedora, Ubuntu, Arch, Debian, RHEL, etc. The truth is, is that all of these, bundle systemd as its init system and are effectively identical. The only true difference between any of these, is the package manager that comes along with the distribution. Granted, I am being a bit reductive here, but my point with this is that you lose most of your identity when you choose to use systemd.

Now I am not saying this is a bad thing. Production-ready Linux Distributions need a great deal of stability, and systemd has decades of bug fixes, security patches, and contributions. Its the valid choice. It just a choice that I rejected.

For other distribution maintainers, you should probably choose systemd. Re-writing this can bring great deals of pain, as it has brought me.

