# OpenDepler

**English** · [Русский](README.ru.md)

OpenDepler is an experimental container runtime and deployment tool for OpenBSD, written in Go. I want to run my own projects on OpenBSD with a Docker-like workflow. Describe an application and its dependencies in the repository, then start the whole project on an OpenBSD server with one command.

**Early development.** The repository contains design documents and a working filesystem experiment. The deployment CLI and daemon are still in design.

## What works today

The [first experiment](experiments/rootfs/) ran on OpenBSD 7.9 (amd64). A child process started with a separate filesystem root using `chroot` and dropped privileges. It could read a file inside that root. Looking up a control file at its original host path returned `ENOENT` (file not found).

One finding affects how application images will be built. Even with `CGO_ENABLED=0`, the test binary needed the dynamic loader and two shared libraries on the test machine.

The experiment covered one trusted process and two paths. Network, process and resource isolation remain unverified. Do not use this prototype to run untrusted code.

## Run the tests

On an OpenBSD amd64 test VM with Go 1.23 or later, run the unit tests from the repository root.

```sh
go test ./...
```

The full experiment requires elevated privileges. Read the [setup instructions](experiments/rootfs/README.md) before running it. The probe uses UID and GID `32767`. Use a disposable VM where those IDs have no access to sensitive resources.

## Planned workflow

- Define a project and its dependencies in version control.
- Choose where to build it and deploy one application or the whole project.
- Inspect running applications, update them and roll back a release.

The proposed CLI, `odep`, will communicate with a local daemon, `opendeplerd`, over a Unix socket. The daemon will manage application processes and store state in SQLite.

Docker Compose is a reference for the workflow. Compatibility with Dockerfiles, Compose files and Linux images is outside the current prototype.

## Documentation

The detailed notes are currently in Russian.

- [Goals and research plan](docs/analytics.md)
- [Proposed architecture](docs/architecture.md)
- [Experiment results and limitations](docs/experiments.md)
