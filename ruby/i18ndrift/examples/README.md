# Example

`locales/fr.yml` is missing `users.show.edit_link` (present in
`locales/en.yml`) and has a blank `greeting`. Run:

```bash
i18ndrift check --base en examples/locales/en.yml examples/locales/fr.yml
```

Expected output:

```
i18ndrift: 2 finding(s)
[ID001] key "users.show.edit_link" exists in "en" but is missing from "fr"
[ID002] key "greeting" has a blank value in "fr"
```
