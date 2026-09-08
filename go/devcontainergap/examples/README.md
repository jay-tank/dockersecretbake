# Examples

- `bad/.devcontainer/` — `privileged: true`, docker.sock mounted, and a
  dangerous capability grant. Fails with three blockers/warnings and exits 1
  even without `--strict`.
- `clean/.devcontainer/` — `remoteUser` set, Dockerfile has a `USER`
  instruction, and the one `runArgs` capability (`NET_ADMIN`) isn't on
  devcontainergap's dangerous list. Exits 0.
- `strict-only/.devcontainer/` — a legitimate-looking `--cap-add=SYS_PTRACE`
  grant (e.g. for an in-container debugger). No blockers, so plain
  `devcontainergap check` exits 0, but `--strict` exits 1 because DC003 is
  still a real warning worth a second look.

Run them from this directory:

```sh
go run .. check bad/.devcontainer
go run .. check clean/.devcontainer
go run .. check strict-only/.devcontainer
go run .. check strict-only/.devcontainer --strict
```
