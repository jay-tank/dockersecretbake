# Examples

`rules/` contains three small Sigma rule fixtures:

- `powershell_download.yml` — tagged `attack.t1059.001` (current ID)
- `rdp_lateral.yml` — tagged `attack.t1021.001` (current ID)
- `legacy_service_exec.yml` — tagged `attack.t1035`, a deprecated ID

`target_ransomware.json` is a target technique list (also available
built-in as the `ransomware-core` profile).

Try it:

```bash
sigmawane coverage examples/rules --profile ransomware-core
sigmawane coverage examples/rules --target examples/target_ransomware.json --json
sigmawane stale examples/rules
```
